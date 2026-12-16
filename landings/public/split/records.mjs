// Only confirmed offline observations are retained. The calculated figure is
// informational, never a stored or spendable balance.
export function cents(text) {
  if (!/^\d{1,6}(?:[.,]\d{1,2})?$/.test(text)) throw new Error('Enter a non-negative euro amount with up to two decimals.');
  const [whole, fraction = ''] = text.split(/[.,]/);
  const amount = Number(whole) * 100 + Number(fraction.padEnd(2, '0'));
  if (amount > 10000000) throw new Error('Enter a cost up to €100,000.');
  return amount;
}

export function sessionKey({date, start}) {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(date) || !Number.isFinite(Date.parse(date)) ||
      new Date(date).toISOString().slice(0,10) !== date || !/^([01]\d|2[0-3]):[0-5]\d$/.test(start)) {
    throw new Error('Enter a valid date and time.');
  }
  return date + 'T' + start;
}

export function balance(records) {
  return records.reduce((sum, { collected, cost }) => {
    if (![collected,cost].every(v => Number.isSafeInteger(v) && v >= 0 && v <= 10000000)) {
      throw new Error('Check the closed session amounts.');
    }
    return sum + collected - cost;
  }, 0);
}

export function groupPrefix(group) {
  return 'togethered:split:1:' + encodeURIComponent(group.trim().toLowerCase()) + ':';
}

export function recordKey(group, session) {
  return groupPrefix(group) + sessionKey(session);
}
