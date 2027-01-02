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
 * WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.  See the
 * License for the specific language governing permissions and limitations
 * under the License.
 *
 */

#endregion

// JobChainingJobListenerTest.cs tests which follow-up jobs a completed job triggers.

using System.Collections.Specialized;

using Quartz.Listeners;

namespace Quartz.Tests.Unit.Listeners;

public sealed class JobChainingJobListenerTest
{
    [Test]
    public async Task EveryFollowUpIsTriggeredInParallelEvenWhenOneCannotBe()
    {
        JobKey parent = new("parent");
        JobKey missing = new("missing");
        JobKey first = new("first");
        JobKey second = new("second");

        JobChainingJobListener chain = new("chain");
        chain.AddJobChainLink(parent, missing);
        chain.AddJobChainLink(parent, first);
        chain.AddJobChainLink(parent, second);

        NameValueCollection properties = new()
        {
            ["quartz.scheduler.instanceName"] = "ChainToSeveralFollowUps",
            ["quartz.serializer.type"] = TestConstants.DefaultSerializerType
        };
        IScheduler scheduler = await QuartzSchedulerBuilder.Create().UseProperties(properties).Build().GetScheduler();
        try
        {
            Meeting meeting = new();
            scheduler.Context["meeting"] = meeting;
            scheduler.ListenerManager.AddJobListener(chain);

            await scheduler.AddJob(JobBuilder.Create<ParentJob>().WithIdentity(parent).StoreDurably().Build());
            await scheduler.AddJob(JobBuilder.Create<MeetingJob>().WithIdentity(first).StoreDurably().Build());
            await scheduler.AddJob(JobBuilder.Create<MeetingJob>().WithIdentity(second).StoreDurably().Build());
            await scheduler.Start();

            await scheduler.TriggerJob(parent);

            Func<Task> bothRunning = () => meeting.BothRunning.WaitAsync(TimeSpan.FromSeconds(10));
            await bothRunning.Should().NotThrowAsync(
                "each follow-up runs until the other has started, so both must be running at once");
        }
        finally
        {
            await scheduler.Shutdown(waitForJobsToComplete: false);
        }
    }

    /// <summary>
    /// A meeting of two running jobs, over once both have arrived.
    /// </summary>
    private sealed class Meeting
    {
        private readonly TaskCompletionSource bothRunning = new(TaskCreationOptions.RunContinuationsAsynchronously);
        private int arrived;

        public Task BothRunning => bothRunning.Task;

        /// <summary>
        /// Records that one more job is running, and completes the meeting on the second.
        /// </summary>
        public void Arrive()
        {
            if (Interlocked.Increment(ref arrived) == 2)
            {
                bothRunning.SetResult();
            }
        }
    }

    /// <summary>
    /// A job that completes at once.
    /// </summary>
    public sealed class ParentJob : IJob
    {
        /// <inheritdoc/>
        public ValueTask Execute(IJobExecutionContext context, CancellationToken cancellationToken = default) => default;
    }

    /// <summary>
    /// A job that runs until another job of its kind is running too.
    /// </summary>
    public sealed class MeetingJob : IJob
    {
        /// <inheritdoc/>
        public async ValueTask Execute(IJobExecutionContext context, CancellationToken cancellationToken = default)
        {
            Meeting meeting = (Meeting) context.Scheduler.Context["meeting"]!;
            meeting.Arrive();
            await meeting.BothRunning.WaitAsync(cancellationToken);
        }
    }
}
