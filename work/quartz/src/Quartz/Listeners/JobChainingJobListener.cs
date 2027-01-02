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

using Microsoft.Extensions.Logging;

using Quartz.Diagnostics;

namespace Quartz.Listeners;

/// <summary>
/// Keeps a collection of mappings of which Jobs to trigger after the completion
/// of a given job.  If this listener is notified of a job completing that has
/// mappings, then it will attempt to trigger every follow-up job, and those may
/// run in parallel.  This achieves "job chaining", or a "poor man's workflow".
///</summary>
/// <remarks>
/// <para>
/// Generally an instance of this listener would be registered as a global
/// job listener, rather than being registered directly to a given job.
/// </para>
/// <para>
/// If for some reason there is a failure creating the trigger for a
/// follow-up job (which would generally only be caused by a rare serious
/// failure in the system, or the non-existence of the follow-up job), an error
/// message is logged, and the other follow-up jobs are still triggered. If you
/// need more rigorous handling of the error, consider scheduling the triggering
/// of the follow-up job within your job itself.
/// </para>
///</remarks>
/// <author>James House</author>
/// <author>Marko Lahma (.NET)</author>
public sealed class JobChainingJobListener : IJobListener
{
    private readonly Dictionary<JobKey, JobKey[]> chainLinks;
    private readonly ILogger<JobChainingJobListener> logger;

    /// <summary>
    /// Construct an instance with the given name.
    /// </summary>
    /// <param name="name">The name of this instance.</param>
    public JobChainingJobListener(string name)
    {
        if (name is null)
        {
            Throw.ArgumentException("Listener name cannot be null!");
        }
        Name = name;
        chainLinks = new Dictionary<JobKey, JobKey[]>();
        logger = LogProvider.CreateLogger<JobChainingJobListener>();
    }

    public string Name { get; }

    /// <summary>
    /// Adds a chain link, so that the completion of the first job also triggers the second.
    /// A job can have several follow-up jobs;
    /// each pair can be added only once, and both keys need a name.
    /// </summary>
    public void AddJobChainLink(JobKey firstJob, JobKey secondJob)
    {
        if (firstJob is null || secondJob is null)
        {
            Throw.ArgumentException("Key cannot be null!");
        }
        if (firstJob.Name is null || secondJob.Name is null)
        {
            Throw.ArgumentException("Key cannot have a null name!");
        }

        JobKey[] followUps = chainLinks.GetValueOrDefault(firstJob, []);
        if (followUps.Contains(secondJob))
        {
            Throw.ArgumentException($"Job '{firstJob}' is already chained to job '{secondJob}'.");
        }

        // The array is replaced, never changed: a completion may be enumerating it across an await.
        chainLinks[firstJob] = [.. followUps, secondJob];
    }

    /// <inheritdoc/>
    public async ValueTask JobWasExecuted(IJobExecutionContext context,
        JobExecutionException? jobException,
        CancellationToken cancellationToken = default)
    {
        if (!chainLinks.TryGetValue(context.JobDetail.Key, out JobKey[]? followUps))
        {
            return;
        }

        foreach (JobKey followUp in followUps)
        {
            logger.LogInformation("Job '{JobKey}' will now chain to Job '{Job}'", context.JobDetail.Key, followUp);

            try
            {
                await context.Scheduler.TriggerJob(followUp, cancellationToken: cancellationToken).ConfigureAwait(false);
            }
            catch (SchedulerException se)
            {
                logger.LogError(se, "Error encountered during chaining to Job '{Job}'", followUp);
            }
        }
    }
}