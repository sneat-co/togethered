// Immutable browser entry point shared with NoticeBoard via a pinned integrity hash.
// Inputs and outputs are integer euro cents, except for counts.
function activityQuote({ cost, count, minimum = 0, fixed = null, capacity = 10000, quorum = 1 }) {
  const valid = (value, limit) => Number.isSafeInteger(value) && value >= 0 && value <= limit;
  if (![cost, minimum, fixed ?? 0].every(v => valid(v, 10000000)) ||
      ![count, capacity, quorum].every(v => valid(v, 10000)) || !quorum || quorum > capacity) {
    throw new RangeError('Check the cost, number of participants and attendance limits.');
  }
  const players = Math.min(count, capacity);
  const waiting = count - players;
  if (!players) return { players, waiting, ready: false, each: null, total: 0, difference: null };
  const perPerson = fixed ?? Math.max(minimum, Math.ceil(cost / players));
  const each = Math.ceil(perPerson / 100) * 100;
  const total = each * players;
  return { players, waiting, ready: players >= quorum, each, total, difference: total - cost };
}

globalThis.activityQuote = activityQuote;
