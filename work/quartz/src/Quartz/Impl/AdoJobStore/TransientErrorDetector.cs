#region License

/*
 * All content copyright Marko Lahma, unless otherwise indicated. All rights reserved.
 *
 * Licensed under the Apache License, Version 2.0 (the "License"); you may not
 * use this file except in compliance with the License. You may obtain a copy
 * of the License at
 *
 *   http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS, WITHOUT
 * WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied. See the
 * License for the specific language governing permissions and limitations
 * under the License.
 *
 */

#endregion

using System.Collections;
using System.Collections.Concurrent;
using System.Data.Common;
using System.Reflection;

namespace Quartz.Impl.AdoJobStore;

/// <summary>
/// Decides whether a failure is worth retrying: a connection that dropped, a deadlock victim, a
/// database that is momentarily too busy — as opposed to a constraint violation or a typo in a
/// statement, which will fail again just as surely the second time.
/// </summary>
/// <remarks>
/// <para>
/// <see cref="AdoJobStoreBase.IsTransient" /> is the seam a store overrides to add its own driver's
/// verdict; this is what it answers with by default. Every signal is inclusive: the first one that
/// says "transient" wins, and the chain of inner exceptions is walked because the store wraps
/// almost everything it catches in a <see cref="JobPersistenceException" />.
/// </para>
/// <para>
/// This used to sniff for a property literally named <c>IsTransient</c> on the exception's type.
/// <see cref="DbException.IsTransient" /> has been on the base class since .NET 6, so the sniffing
/// bought nothing and cost a good deal: reading the property short-circuited the whole rest of the
/// method, which meant a driver reporting <see langword="false" /> — every SQLite driver does, for a
/// database that is merely busy — silently skipped the checks written for exactly that case.
/// </para>
/// </remarks>
internal static class TransientErrorDetector
{
    /// <summary>
    /// Whether <paramref name="exception" />, or anything it wraps, describes a failure that is worth
    /// retrying.
    /// </summary>
    public static bool IsTransient(Exception exception)
    {
        for (Exception? candidate = exception; candidate is not null; candidate = candidate.InnerException)
        {
            if (candidate is TimeoutException
                || candidate is DbException { IsTransient: true }
                || ReportsRolledBackTransaction(candidate)
                || CarriesTransientError(candidate)
                || IsTransientMySqlError(candidate)
                || IsSqliteBusyOrLocked(candidate))
            {
                return true;
            }
        }

        return false;
    }

    /// <summary>
    /// Reports whether an exception, or one entry of its error collection, carries a SQLSTATE saying that
    /// the database rolled the transaction back and that running it again can succeed.
    /// </summary>
    private static bool ReportsRolledBackTransaction(object source)
    {
        // Firebird's driver leaves DbException.SqlState null and spells its own property SQLSTATE, and
        // ODBC has SQLState on each error. A type can have two of these, so every spelling is read.
        PropertyInfo[] properties = sqlStateProperties.GetOrAdd(
            source.GetType(),
            static type => Array.FindAll(
                type.GetProperties(BindingFlags.Instance | BindingFlags.Public),
                static property => property.Name.Equals(nameof(DbException.SqlState), StringComparison.OrdinalIgnoreCase)));

        foreach (PropertyInfo property in properties)
        {
            if (property.GetValue(source) is string sqlState && IsRolledBackSqlState(sqlState))
            {
                return true;
            }
        }

        return false;
    }

    private static readonly ConcurrentDictionary<Type, PropertyInfo[]> sqlStateProperties = new();

    /// <summary>
    /// Reports whether a SQLSTATE stands for a rolled back transaction that can succeed when it is run again.
    /// </summary>
    private static bool IsRolledBackSqlState(string sqlState)
    {
        // Not the whole of class 40: 40002 is a constraint violation, which fails again, and 40003
        // leaves open whether the statement completed, so running it again could do the work twice.
        return sqlState
            is "40000" // transaction rollback, no subclass
            or "40001" // serialization failure, which most databases also report for a deadlock
            or "40P01"; // PostgreSQL: deadlock detected
    }

    /// <summary>
    /// Reports whether any entry of an exception's error collection describes a transient failure.
    /// Any exception with such a collection counts, whether or not it is a <see cref="DbException" />.
    /// </summary>
    private static bool CarriesTransientError(Exception exception)
    {
        // By reflection, because Quartz references no database driver and the numbers live on
        // SqlException.Errors[n].Number, which DbException does not surface: DbException.SqlState is
        // null on both SqlClients and on Oracle's driver. The property lookups are remembered per type,
        // so this costs a few dictionary reads per error after the first.
        Type exceptionType = exception.GetType();
        PropertyInfo? errorsProperty = errorsProperties.GetOrAdd(
            exceptionType,
            static type => type.GetProperty("Errors", BindingFlags.Instance | BindingFlags.Public));

        if (errorsProperty?.GetValue(exception) is not IEnumerable errors)
        {
            return false;
        }

        // Oracle numbers its errors in the same range as SQL Server, with other meanings: 64 is a
        // dropped connection on SQL Server and an object too large to allocate on Oracle. Firebird's
        // collection also holds numeric message arguments, such as a line and a column.
        bool isOracle = exceptionType.Name is "OracleException";
        bool isFirebird = exceptionType.Name is "FbException";

        // https://docs.microsoft.com/en-us/dotnet/api/system.data.sqlclient.sqlexception
        // "SqlException always contains at least one instance of SqlError"
        foreach (object? error in errors)
        {
            if (error is null)
            {
                continue;
            }

            if (ReportsRolledBackTransaction(error))
            {
                return true;
            }

            if (!isFirebird
                && ReadNumber(error) is int errorNumber
                && (isOracle ? IsTransientOracleErrorNumber(errorNumber) : IsTransientSqlServerErrorNumber(errorNumber)))
            {
                return true;
            }
        }

        return false;
    }

    /// <summary>
    /// Returns the value of the <c>Number</c> property of an exception or error, or
    /// <see langword="null" /> when it has no such integer.
    /// </summary>
    private static int? ReadNumber(object source)
    {
        PropertyInfo? numberProperty = numberProperties.GetOrAdd(
            source.GetType(),
            static type => type.GetProperty("Number", BindingFlags.Instance | BindingFlags.Public));

        return numberProperty?.GetValue(source) as int?;
    }

    /// <summary>
    /// Reports whether an Oracle error number stands for a failure that can succeed when it is run again.
    /// </summary>
    private static bool IsTransientOracleErrorNumber(int errorNumber)
    {
        // Not ORA-02091, "transaction rolled back": it also heads the report of a deferred constraint
        // that failed at commit, which fails again.
        return errorNumber
            is 20 // ORA-00020: maximum number of processes exceeded
            or 60 // ORA-00060: deadlock detected while waiting for resource
            or 4020 // ORA-04020: deadlock detected while trying to lock object
            or 8177; // ORA-08177: can't serialize access for this transaction
    }

    /// <summary>
    /// Reports whether the exception is a MySQL error whose number stands for a failure that can succeed
    /// when it is run again.
    /// </summary>
    private static bool IsTransientMySqlError(Exception exception)
    {
        // MySql.Data and MySqlConnector share the type name, and only the second is known to give a
        // verdict of its own through DbException.IsTransient.
        return exception.GetType().Name is "MySqlException"
            && ReadNumber(exception)
                is 1205 // ER_LOCK_WAIT_TIMEOUT
                or 1213 // ER_LOCK_DEADLOCK
                or 3101; // ER_TRANSACTION_ROLLBACK_DURING_COMMIT
    }

    private static readonly ConcurrentDictionary<Type, PropertyInfo?> errorsProperties = new();

    private static readonly ConcurrentDictionary<Type, PropertyInfo?> numberProperties = new();

    /// <summary>
    /// Taken from https://github.com/aspnet/EntityFrameworkCore/blob/d59be61006d78d507dea07a9779c3c4103821ca3/src/EFCore.SqlServer/Storage/Internal/SqlServerTransientExceptionDetector.cs
    /// and merged with https://docs.microsoft.com/en-us/azure/sql-database/sql-database-develop-error-messages
    ///
    /// Copied from EFCore because it states "not intended to be used directly from your code" and we don't
    /// want EF leaking into Quartz.
    /// </summary>
    private static bool IsTransientSqlServerErrorNumber(int errorNumber)
    {
        switch (errorNumber)
        {
            // SQL Error Code: 49920
            // Cannot process request. Too many operations in progress for subscription "%ld".
            // The service is busy processing multiple requests for this subscription.
            // Requests are currently blocked for resource optimization. Query sys.dm_operation_status for operation status.
            // Wait until pending requests are complete or delete one of your pending requests and retry your request later.
            case 49920:
            // SQL Error Code: 49919
            // Cannot process create or update request. Too many create or update operations in progress for subscription "%ld".
            // The service is busy processing multiple create or update requests for your subscription or server.
            // Requests are currently blocked for resource optimization. Query sys.dm_operation_status for pending operations.
            // Wait till pending create or update requests are complete or delete one of your pending requests and
            // retry your request later.
            case 49919:
            // SQL Error Code: 49918
            // Cannot process request. Not enough resources to process request.
            // The service is currently busy.Please retry the request later.
            case 49918:
            // SQL Error Code: 41839
            // Transaction exceeded the maximum number of commit dependencies.
            case 41839:
            // SQL Error Code: 41325
            // The current transaction failed to commit due to a serializable validation failure.
            case 41325:
            // SQL Error Code: 41305
            // The current transaction failed to commit due to a repeatable read validation failure.
            case 41305:
            // SQL Error Code: 41302
            // The current transaction attempted to update a record that has been updated since the transaction started.
            case 41302:
            // SQL Error Code: 41301
            // Dependency failure: a dependency was taken on another transaction that later failed to commit.
            case 41301:
            // SQL Error Code: 40613
            // Database XXXX on server YYYY is not currently available. Please retry the connection later.
            // If the problem persists, contact customer support, and provide them the session tracing ID of ZZZZZ.
            case 40613:
            // SQL Error Code: 40501
            // The service is currently busy. Retry the request after 10 seconds. Code: (reason code to be decoded).
            case 40501:
            // SQL Error Code: 40197
            // The service has encountered an error processing your request. Please try again.
            case 40197:
            // SQL Error Code: 10929
            // Resource ID: %d. The %s minimum guarantee is %d, maximum limit is %d and the current usage for the database is %d.
            // However, the server is currently too busy to support requests greater than %d for this database.
            // For more information, see http://go.microsoft.com/fwlink/?LinkId=267637. Otherwise, please try again.
            case 10929:
            // SQL Error Code: 10928
            // Resource ID: %d. The %s limit for the database is %d and has been reached. For more information,
            // see http://go.microsoft.com/fwlink/?LinkId=267637.
            case 10928:
            // SQL Error Code: 10060
            // A network-related or instance-specific error occurred while establishing a connection to SQL Server.
            // The server was not found or was not accessible. Verify that the instance name is correct and that SQL Server
            // is configured to allow remote connections. (provider: TCP Provider, error: 0 - A connection attempt failed
            // because the connected party did not properly respond after a period of time, or established connection failed
            // because connected host has failed to respond.)"}
            case 10060:
            // SQL Error Code: 10054
            // A transport-level error has occurred when sending the request to the server.
            // (provider: TCP Provider, error: 0 - An existing connection was forcibly closed by the remote host.)
            case 10054:
            // SQL Error Code: 10053
            // A transport-level error has occurred when receiving results from the server.
            // An established connection was aborted by the software in your host machine.
            case 10053:
            // SQL Error Code: 3960
            // Snapshot isolation transaction aborted due to update conflict. Retry the transaction.
            case 3960:
            // SQL Error Code: 1205
            // Deadlock
            case 1205:
            // SQL Error Code: 233
            // The client was unable to establish a connection because of an error during connection initialization process before login.
            // Possible causes include the following: the client tried to connect to an unsupported version of SQL Server;
            // the server was too busy to accept new connections; or there was a resource limitation (insufficient memory or maximum
            // allowed connections) on the server. (provider: TCP Provider, error: 0 - An existing connection was forcibly closed by
            // the remote host.)
            case 233:
            // SQL Error Code: 121
            // The semaphore timeout period has expired
            case 121:
            // SQL Error Code: 64
            // A connection was successfully established with the server, but then an error occurred during the login process.
            // (provider: TCP Provider, error: 0 - The specified network name is no longer available.)
            case 64:
            // DBNETLIB Error Code: 20
            // The instance of SQL Server you attempted to connect to does not support encryption.
            case 20:
            // Login to read - secondary failed due to long wait on 'HADR_DATABASE_WAIT_FOR_TRANSITION_TO_VERSIONING'.
            // The replica is not available for login because row versions are missing for transactions that were in-flight
            // when the replica was recycled.The issue can be resolved by rolling back or committing the active transactions on
            // the primary replica.Occurrences of this condition can be minimized by avoiding long write transactions on the primary.
            case 4221:
            // Cannot open database "%.*ls" requested by the login. The login failed
            case 4060:
            // SQL Error Code: 11001
            // A network-related or instance-specific error occurred while establishing a connection to SQL Server.
            // The server was not found or was not accessible. Verify that the instance name is correct and that SQL
            // Server is configured to allow remote connections. (provider: TCP Provider, error: 0 - No such host is known.)
            case 11001:
                return true;
            // This exception can be thrown even if the operation completed succesfully, so it's safer to let the application fail.
            // DBNETLIB Error Code: -2
            // Timeout expired. The timeout period elapsed prior to completion of the operation or the server is not responding. The statement has been terminated.
            //case -2:
            default:
                return false;
        }
    }

    /// <summary>
    /// Whether the exception is a SQLite BUSY (error code 5) or LOCKED (error code 6) error, meaning
    /// another connection holds the write lock and the operation is worth trying again.
    /// </summary>
    /// <remarks>
    /// By reflection, for the same reason as the SQL Server numbers: Quartz references no SQLite
    /// driver. The two shipped ones spell the code differently — Microsoft.Data.Sqlite as an
    /// <c>int SqliteErrorCode</c>, System.Data.SQLite as a <c>ResultCode</c> enum — and neither
    /// reports the condition through <see cref="DbException.IsTransient" />.
    /// </remarks>
    private static bool IsSqliteBusyOrLocked(Exception exception)
    {
        Type type = exception.GetType();
        if (type.Name is not "SqliteException" and not "SQLiteException")
        {
            return false;
        }

        PropertyInfo? sqliteErrorCode = sqliteErrorCodeProperties.GetOrAdd(
            type,
            static t => t.GetProperty("SqliteErrorCode", BindingFlags.Instance | BindingFlags.Public));

        if (sqliteErrorCode is not null)
        {
            return sqliteErrorCode.GetValue(exception) is 5 /* SQLITE_BUSY */ or 6 /* SQLITE_LOCKED */;
        }

        PropertyInfo? resultCode = sqliteResultCodeProperties.GetOrAdd(
            type,
            static t => t.GetProperty("ResultCode", BindingFlags.Instance | BindingFlags.Public));

        return resultCode?.GetValue(exception)?.ToString() is "Busy" or "Locked";
    }

    private static readonly ConcurrentDictionary<Type, PropertyInfo?> sqliteErrorCodeProperties = new();

    private static readonly ConcurrentDictionary<Type, PropertyInfo?> sqliteResultCodeProperties = new();
}
