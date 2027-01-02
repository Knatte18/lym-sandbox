using Microsoft.Extensions.DependencyInjection;

using Quartz.Configuration;
using Quartz.Impl;

namespace Quartz;

/// <summary>
/// A scheduler factory that owns the container its scheduler was built from.
/// </summary>
/// <remarks>
/// <para>
/// This is what <see cref="QuartzSchedulerBuilder.Build"/> returns. A scheduler built without an
/// application-supplied container has one of its own, and something has to own it — so the factory
/// does, and disposing the factory shuts down the schedulers built from that container, then disposes
/// the container and everything in it.
/// </para>
/// <para>
/// Disposal is asynchronous where the caller can await it: shutting a scheduler down is asynchronous
/// work, and <see cref="IDisposable.Dispose"/> can only block on it. Prefer
/// <c>await using</c> over <c>using</c>.
/// </para>
/// <para>
/// Disposal does not wait for running jobs. Call <see cref="IScheduler.Shutdown"/> with
/// <c>waitForJobsToComplete: true</c> first when they should be allowed to finish.
/// </para>
/// <para>
/// A caller that never disposes behaves exactly as one did with the process-lifetime scheduler of
/// earlier versions: the scheduler runs until the process ends.
/// </para>
/// </remarks>
public sealed class StandaloneSchedulerFactory : ISchedulerFactory, IDisposable, IAsyncDisposable
{
    private readonly ServiceProvider provider;
    private readonly ISchedulerFactory inner;
    private int disposed;

    internal StandaloneSchedulerFactory(ServiceProvider provider)
    {
        this.provider = provider;
        inner = provider.GetRequiredService<ISchedulerFactory>();
    }

    /// <inheritdoc />
    public ValueTask<List<IScheduler>> GetAllSchedulers(CancellationToken cancellationToken = default)
    {
        return inner.GetAllSchedulers(cancellationToken);
    }

    /// <inheritdoc />
    public ValueTask<IScheduler> GetScheduler(CancellationToken cancellationToken = default)
    {
        return inner.GetScheduler(cancellationToken);
    }

    /// <inheritdoc />
    public ValueTask<IScheduler?> LookupScheduler(string schedulerName, CancellationToken cancellationToken = default)
    {
        return inner.LookupScheduler(schedulerName, cancellationToken);
    }

    /// <summary>
    /// Shuts down every scheduler built from the container this factory owns, then disposes the container.
    /// Disposing again does nothing.
    /// </summary>
    public void Dispose()
    {
        // On the thread pool, so that a caller with a synchronization context cannot deadlock on a
        // listener, plugin or service that resumes on the context this call is blocking.
        Task.Run(() => DisposeAsync().AsTask()).GetAwaiter().GetResult();
    }

    /// <inheritdoc cref="Dispose" />
    public async ValueTask DisposeAsync()
    {
        if (Interlocked.Exchange(ref disposed, 1) == 1)
        {
            return;
        }

        try
        {
            await ShutdownBuiltSchedulers().ConfigureAwait(false);
        }
        finally
        {
            await provider.DisposeAsync().ConfigureAwait(false);
        }
    }

    /// <summary>
    /// Shuts down the schedulers the container built, the named ones included.
    /// A scheduler bound into the container's repository by hand belongs to whoever built it, and is left running.
    /// </summary>
    private Task ShutdownBuiltSchedulers(CancellationToken cancellationToken = default)
    {
        List<ISchedulerFactory> factories = [inner];
        foreach (string name in provider.GetRequiredService<SchedulerNameRegistry>().Names)
        {
            factories.Add(provider.GetRequiredKeyedService<ISchedulerFactory>(name));
        }

        return Task.WhenAll(factories
            .OfType<DefaultSchedulerFactory>()
            .Select(factory => factory.ShutdownBuiltScheduler(cancellationToken).AsTask()));
    }
}
