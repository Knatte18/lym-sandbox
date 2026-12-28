// Draft.cs holds a roster under work, which one run of the search improves by swapping days between people.

using System.Numerics;

namespace LymCsharp.Roster;

/// <summary>
/// A roster under work, and the best roster it has been.
/// Every shift has the number of people it needs at all times, but the work may pass through broken hard rules.
/// </summary>
internal sealed class Draft
{
    private const int LongestSwap = 10;
    private const int Stages = 200;
    private const double FirstTemperature = 60;
    private const double Cooling = 0.983;

    // The weights of the higher ranks grow this much from stage to stage.
    // In the last stage each one outweighs all that a swap can save on the ranks below it.
    private const double RuleWeightGrowth = 1.1;
    private const double HolidayDayWeightGrowth = 1.08;
    private const double HolidaySquareWeightGrowth = 1.042;

    private double _ruleWeight = 400;
    private double _holidayDayWeight = 250;
    private double _holidaySquareWeight = 25;

    private readonly RosterCase _rosterCase;
    private readonly RandomNumbers _random;
    private readonly PersonCost[] _costs;
    private readonly SkillCover[] _skills;
    private readonly WorkDays[] _shifts;
    private readonly Cost[] _costNow;
    private Cost _total;
    private WorkDays[] _best;

    /// <summary>
    /// Starts from people put on shifts at random.
    /// On every day, the case must need no more people than it has.
    /// </summary>
    public Draft(RosterCase rosterCase, RandomNumbers random)
    {
        var weights = new Weights(rosterCase);
        _rosterCase = rosterCase;
        _random = random;
        _costs = [.. rosterCase.People.Select(person => new PersonCost(rosterCase, weights, person))];
        _shifts = FillAtRandom(rosterCase, random);
        _skills = [.. SkillsNeeded(rosterCase).Select(skill => new SkillCover(rosterCase, skill, _shifts))];
        _costNow = [.. _shifts.Select((shifts, person) => _costs[person].Of(shifts))];
        _total = _costNow.Aggregate((sum, cost) => sum + cost)
                 + new Cost(_skills.Sum(skill => skill.Missing), 0, 0, 0, 0);
        _best = [.. _shifts];
        BestCost = _total;
    }

    /// <summary>
    /// The cost of the best roster so far.
    /// </summary>
    public Cost BestCost { get; private set; }

    /// <summary>
    /// Whether the best roster so far keeps every hard rule.
    /// </summary>
    public bool HasRoster => BestCost.BrokenRules == 0;

    /// <summary>
    /// Tries a number of swaps in each of a fixed number of stages, and keeps the best roster seen.
    /// A swap that makes the roster worse is accepted less and less often from stage to stage.
    /// </summary>
    public void Improve(int swapsPerStage)
    {
        var temperature = FirstTemperature;
        for (var stage = 0; stage < Stages; stage++)
        {
            for (var swap = 0; swap < swapsPerStage; swap++)
            {
                TrySwap(temperature);
            }

            temperature *= Cooling;
            _ruleWeight *= RuleWeightGrowth;
            _holidayDayWeight *= HolidayDayWeightGrowth;
            _holidaySquareWeight *= HolidaySquareWeightGrowth;
        }
    }

    /// <summary>
    /// Returns the best roster so far.
    /// </summary>
    public DutyRoster ToRoster()
    {
        var roster = new DutyRoster(_rosterCase.Days);
        foreach (var (person, day, shift) in Places(_best))
        {
            roster.Assign(person, day, shift);
        }

        return roster;
    }

    /// <summary>
    /// Adds, for each day and shift, how many people the best roster lacks there
    /// once everyone the hard rules forbid is taken off it.
    /// </summary>
    public void AddMissingPeople(int[,] missing)
    {
        var allowed = new DutyRoster(_rosterCase.Days);
        foreach (var (person, day, shift) in Places(_best))
        {
            if (HardRules.AllowNext(allowed, person, day, shift))
            {
                allowed.Assign(person, day, shift);
            }
        }

        for (var day = 0; day < _rosterCase.Days; day++)
        {
            foreach (var shift in Shifts.All)
            {
                var need = _rosterCase.NeedOf(day, shift);
                var people = allowed.PeopleOn(day, shift);
                missing[day, (int)shift] += need.Skills
                    .Select(skill => skill.Value - people.Count(person => person.Skills.Contains(skill.Key)))
                    .Append(need.People - people.Count)
                    .Max();
            }
        }
    }

    /// <summary>
    /// Returns shifts for each person of the case, with the right number of people on each shift
    /// and people who are absent only where nobody else is left.
    /// </summary>
    private static WorkDays[] FillAtRandom(RosterCase rosterCase, RandomNumbers random)
    {
        var shifts = new WorkDays[rosterCase.People.Count];
        for (var day = 0; day < rosterCase.Days; day++)
        {
            var order = Enumerable.Range(0, shifts.Length)
                .OrderBy(person => rosterCase.People[person].Absent.Contains(day))
                .ThenBy(_ => random.Fraction())
                .ToList();
            var bit = 1u << day;
            var next = 0;
            foreach (var shift in Shifts.All)
            {
                foreach (var person in order.GetRange(next, rosterCase.NeedOf(day, shift).People))
                {
                    var only = new WorkDays(
                        shift == Shift.Day ? bit : 0, shift == Shift.Evening ? bit : 0, shift == Shift.Night ? bit : 0);
                    shifts[person] = shifts[person].With(only, bit);
                    next++;
                }
            }
        }

        return shifts;
    }

    /// <summary>
    /// Returns every skill that some shift of the case needs, each once.
    /// </summary>
    private static IEnumerable<string> SkillsNeeded(RosterCase rosterCase) =>
        Enumerable.Range(0, rosterCase.Days)
            .SelectMany(day => Shifts.All.SelectMany(shift => rosterCase.NeedOf(day, shift).Skills.Keys))
            .Distinct();

    /// <summary>
    /// Returns one number for how much worse a change makes the roster, below zero when it is better.
    /// </summary>
    private double Weigh(Cost change) =>
        _ruleWeight * change.BrokenRules
        + _holidayDayWeight * change.HolidayDays
        + _holidaySquareWeight * change.HolidaySquares
        + 10 * change.Points
        + change.Unrest;

    /// <summary>
    /// Returns the inverse of the chance to accept a change that is worse by some multiple of the temperature.
    /// It is close to the exponential function, but uses only arithmetic that is exact to the bit on every machine.
    /// </summary>
    private static double InverseChance(double worse)
    {
        var power = 1 + worse / 1024;
        for (var doubling = 0; doubling < 10; doubling++)
        {
            power *= power;
        }

        return power;
    }

    /// <summary>
    /// Swaps some days in a row between two people, all chosen at random,
    /// unless it makes the roster too much worse for the temperature.
    /// </summary>
    private void TrySwap(double temperature)
    {
        var one = _random.Below(_shifts.Length);
        var other = _random.Below(_shifts.Length);
        var days = ((1u << (1 + _random.Below(LongestSwap))) - 1) << _random.Below(_rosterCase.Days);
        var newOne = _shifts[one].With(_shifts[other], days);
        if (newOne == _shifts[one])
        {
            return;
        }

        var newOther = _shifts[other].With(_shifts[one], days);
        var costOne = _costs[one].Of(newOne);
        var costOther = _costs[other].Of(newOther);
        var change = costOne - _costNow[one] + (costOther - _costNow[other]);
        var missingSkills = 0;
        foreach (var skill in _skills)
        {
            missingSkills += skill.ChangeInMissing(one, other, _shifts[one], newOne);
        }

        change += new Cost(missingSkills, 0, 0, 0, 0);
        var worse = Weigh(change);
        if (worse > 0 && _random.Fraction() * InverseChance(worse / temperature) >= 1)
        {
            return;
        }

        foreach (var skill in _skills)
        {
            skill.Swap(one, other, _shifts[one], newOne);
        }

        (_shifts[one], _shifts[other]) = (newOne, newOther);
        (_costNow[one], _costNow[other]) = (costOne, costOther);
        _total += change;
        if (_total.CompareTo(BestCost) < 0)
        {
            BestCost = _total;
            _shifts.CopyTo(_best, 0);
        }
    }

    /// <summary>
    /// Returns every place that some shifts fill, in the order of the days.
    /// </summary>
    private IEnumerable<(Person Person, int Day, Shift Shift)> Places(WorkDays[] shifts) =>
        from day in Enumerable.Range(0, _rosterCase.Days)
        from shift in Shifts.All
        from person in Enumerable.Range(0, shifts.Length)
        where (shifts[person].On(shift) >> day & 1) == 1
        select (_rosterCase.People[person], day, shift);

    /// <summary>
    /// How many people with one skill are on each shift of a draft, beside how many it needs.
    /// </summary>
    private sealed class SkillCover
    {
        private readonly bool[] _hasSkill;
        private readonly int[] _spare;

        /// <summary>
        /// Counts the people with a skill in the shifts of each person of a case.
        /// </summary>
        public SkillCover(RosterCase rosterCase, string skill, WorkDays[] shifts)
        {
            _hasSkill = [.. rosterCase.People.Select(person => person.Skills.Contains(skill))];
            _spare = new int[rosterCase.Days * Shifts.All.Count];
            for (var place = 0; place < _spare.Length; place++)
            {
                var (day, shift) = (place / Shifts.All.Count, (Shift)(place % Shifts.All.Count));
                var skilled = shifts.Where((work, person) => _hasSkill[person] && (work.On(shift) >> day & 1) == 1).Count();
                _spare[place] = skilled - rosterCase.NeedOf(day, shift).Skills.GetValueOrDefault(skill);
            }
        }

        /// <summary>
        /// How many more people with the skill the shifts need together.
        /// </summary>
        public int Missing => _spare.Sum(spare => Math.Max(0, -spare));

        /// <summary>
        /// Returns how many more people with the skill would be missing after two people swap some days.
        /// The first person's shifts are given as they are before and after the swap.
        /// </summary>
        public int ChangeInMissing(int one, int other, WorkDays before, WorkDays after)
        {
            if (_hasSkill[one] == _hasSkill[other])
            {
                return 0;
            }

            var (lost, gained) = _hasSkill[one] ? (before, after) : (after, before);
            var change = 0;
            foreach (var shift in Shifts.All)
            {
                for (var days = lost.On(shift) & ~gained.On(shift); days != 0; days &= days - 1)
                {
                    change += _spare[PlaceOf(days, shift)] <= 0 ? 1 : 0;
                }

                for (var days = gained.On(shift) & ~lost.On(shift); days != 0; days &= days - 1)
                {
                    change -= _spare[PlaceOf(days, shift)] < 0 ? 1 : 0;
                }
            }

            return change;
        }

        /// <summary>
        /// Counts anew after two people swap some days.
        /// The first person's shifts are given as they are before and after the swap.
        /// </summary>
        public void Swap(int one, int other, WorkDays before, WorkDays after)
        {
            if (_hasSkill[one] == _hasSkill[other])
            {
                return;
            }

            var (lost, gained) = _hasSkill[one] ? (before, after) : (after, before);
            foreach (var shift in Shifts.All)
            {
                for (var days = lost.On(shift) & ~gained.On(shift); days != 0; days &= days - 1)
                {
                    _spare[PlaceOf(days, shift)]--;
                }

                for (var days = gained.On(shift) & ~lost.On(shift); days != 0; days &= days - 1)
                {
                    _spare[PlaceOf(days, shift)]++;
                }
            }
        }

        /// <summary>
        /// Returns where the counts of a shift stand for the first of some days.
        /// </summary>
        private static int PlaceOf(uint days, Shift shift) =>
            BitOperations.TrailingZeroCount(days) * Shifts.All.Count + (int)shift;
    }
}
