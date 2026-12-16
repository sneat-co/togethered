import { balance, cents, groupPrefix, recordKey, sessionKey } from './records.mjs';

const $ = id => document.getElementById(id);
const money = amount => new Intl.NumberFormat('en-IE', {
  style: 'currency', currency: 'EUR', minimumFractionDigits: amount % 100 ? 2 : 0
}).format(amount / 100);
const signed = amount => (amount > 0 ? '+' : '') + money(amount);
const params = new URLSearchParams(location.hash.slice(1));
const pilot = params.get('from') === 'caherconlish';
const today = new Intl.DateTimeFormat('sv-SE', { timeZone: 'Europe/Dublin' }).format(new Date());
const fields = ['group','date','start','count','mode','cost','fee','capacity','quorum'];
const snapshot = () => Object.fromEntries(fields.map(id => [id, $(id).value.trim()]));
const defaultGroup = 'Social Basketball · Caherconlish';
$('group').value = pilot ? defaultGroup : 'Group activity';
$('date').value = today;
$('start').value = pilot ? '21:00' : '19:00';
$('back').hidden = !pilot;
$('setup').open = !pilot;
for (const id of fields) if (params.has(id)) $(id).value = params.get(id).slice(0,64);

function loadGroup(group) {
  const prefix = groupPrefix(group);
  return Object.keys(localStorage).filter(key => key.startsWith(prefix)).sort().reverse().map(key => {
    const row = JSON.parse(localStorage.getItem(key));
    if (key !== recordKey(group, row)) throw new Error('Invalid session');
    return row;
  });
}

let view, draft;

function showHistory(group) {
  const rows = loadGroup(group);
  const sum = balance(rows);
  $('balance').textContent = money(sum);
  $('historyTitle').textContent = 'Session history (' + rows.length + ')';
  $('history').replaceChildren();
  $('export').disabled = !rows.length;
  if (rows.length) {
    $('shareBalance').hidden = false;
    const summary = rows.slice(0,4).map(r => r.date + ' ' + r.start + ' · ' + money(r.collected) + ' collected − ' + money(r.cost) + ' cost = ' + signed(r.collected-r.cost));
    $('shareBalance').href = 'https://wa.me/?text=' + encodeURIComponent([group, 'Group cash balance: ' + money(sum) + ' across ' + rows.length + ' closed session(s)', 'Latest sessions:', ...summary].join('\n'));
  }
  for (const row of rows) {
    const button = document.createElement('button');
    button.textContent = row.date + ' · ' + row.start + ' · ' + signed(row.collected-row.cost);
    const line = document.createElement('small');
    line.textContent = row.count + ' people · ' + money(row.collected) + ' in · ' + money(row.cost) + ' out';
    button.append(document.createElement('br'), line);
    button.onclick = () => openClose(row);
    $('history').append(button);
  }
  return {rows, sum};
}

function update() {
  const s = snapshot();
  view = null;
  $('heading').textContent = s.group || 'Split the cost';
  $('feeLabel').textContent = s.mode === 'fixed' ? 'Fixed contribution (€)' : 'Minimum per person (€)';
  $('when').textContent = '';
  $('alert').textContent = '';
  $('rule').textContent = 'Enter a player count and session details.';
  $('projection').textContent = '';
  $('shareBalance').hidden = true;
  $('copied').textContent = 'Links share this estimate only. They don’t update when your poll changes.';
  $('close').disabled = $('copy').disabled = true;
  $('whatsapp').removeAttribute('href');
  $('whatsapp').setAttribute('aria-disabled','true');
  for(const id of ['each','total','costOut','extra','balance']) $(id).textContent = '—';
  let history;
  $('history').replaceChildren();
  $('export').disabled = true;
  try {
    history = showHistory(s.group);
    $('storage').textContent = 'Cash summary on this device only. Select a past session to correct it. Download a copy before clearing your data.';
  } catch {
    $('storage').textContent = 'Local history unavailable. Closing sessions is disabled.';
  }
  try {
    if (!s.group || !s.mode || !s.count || !$('capacity').validity.valid) throw new Error('Check the group, pricing and turnout.');
    const key = sessionKey(s);
    const day = new Date(s.date + 'T12:00Z').toLocaleDateString('en-IE', {weekday:'long',day:'numeric',month:'long',year:'numeric',timeZone:'UTC'});
    $('when').textContent = day + ' · ' + s.start + (pilot && s.group === defaultGroup ? ' · Sports Arena, Millennium Centre' : '');
    const cost = cents(s.cost);
    const fee = cents(s.fee);
    const q = globalThis.activityQuote({cost, count:Number(s.count), quorum:Number(s.quorum),
      capacity: Number(s.capacity || 10000), ...(s.mode === 'fixed' ? {fixed:fee} : {minimum:fee})});
    if(!q.players) throw new Error('Add at least one confirmed participant.');
    const attendance = q.players + (q.players === 1 ? ' person' : ' people');
    $('each').textContent = money(q.each);
    $('rule').textContent = (s.mode === 'fixed' ? 'Fixed rate ' + money(fee) : money(cost) + ' ÷ ' + attendance + ' · ' + money(fee) + ' minimum') + ' · Rounded up to whole euros';
    $('total').textContent = money(q.total);
    $('costOut').textContent = money(cost);
    $('extra').textContent = signed(q.difference);
    const alerts = [];
    if (!q.ready) alerts.push('Below minimum turnout. Need ' + (Number(s.quorum)-q.players) + ' more.');
    if (q.waiting) alerts.push(q.waiting + ' on the waiting list, excluded from the split.');
    if (q.difference < 0) alerts.push('Shortfall of ' + money(-q.difference) + '.');
    $('alert').textContent = alerts.join(' ');
    const previous = history?.rows.find(r => sessionKey(r) === key);
    $('close').textContent = previous ? 'Review closed session' : 'Close session';
    $('close').disabled = !history || (!previous && !q.ready);
    if(history) $('projection').textContent = previous
      ? 'Already included: ' + signed(previous.collected-previous.cost) + '. Editing estimates never changes closed figures.'
      : q.ready ? 'If everyone pays, the new balance would be ' + money(history.sum+q.difference) + '.' : 'Minimum turnout has not been reached.';
    const url = new URL('/split/', location.origin);
    url.hash = new URLSearchParams(pilot && s.group === defaultGroup ? {...s,from:'caherconlish'} : s);
    const text = [s.group, $('when').textContent, attendance + ' × ' + money(q.each) + ' = ' + money(q.total),
      'Cost ' + money(cost) + ' · Estimated group change ' + signed(q.difference), ...alerts, url.href].join('\n');
    $('whatsapp').href = 'https://wa.me/?text=' + encodeURIComponent(text);
    $('whatsapp').removeAttribute('aria-disabled');
    $('copy').disabled = false;
    view = {s,q,cost,url,previous};
  } catch(error) {
    $('alert').textContent = error.message;
  }
}

function openClose(previous) {
  const row = previous ?? {date:view.s.date,start:view.s.start,count:view.q.players,cost:view.cost,collected:view.q.total};
  const group = $('group').value.trim();
  const key = recordKey(group,row);
  const expected = previous ? JSON.stringify(previous) : null;
  draft = {key,expected,group,row};
  $('dialogTitle').textContent = previous ? 'Correct session' : 'Close session';
  $('identity').textContent = group + ' · ' + row.date + ' · ' + row.start;
  $('people').value = row.count;
  $('cash').value = (row.collected/100).toFixed(2);
  $('paid').value = (row.cost/100).toFixed(2);
  previewClose();
  $('dialog').showModal();
}
function previewClose() {
  try {
    const delta = cents($('cash').value) - cents($('paid').value);
    const prior = draft.expected ? draft.row.collected - draft.row.cost : 0;
    $('change').textContent = 'Session: ' + signed(delta) + '. New group balance: ' +
      money(balance(loadGroup(draft.group)) + delta - prior) + '.';
    $('save').disabled = !$('people').validity.valid;
  } catch {
    $('change').textContent = 'Check both euro amounts.';
    $('save').disabled = true;
  }
}
$('confirm').oninput = previewClose;
$('confirm').onsubmit = async event => {
  event.preventDefault();
  const {key,expected,row} = draft;
  const entry = {...row, count:Number($('people').value), collected:cents($('cash').value),cost:cents($('paid').value)};
  $('save').disabled = true;
  try {
    await navigator.locks.request(key, () => {
      if(localStorage.getItem(key) !== expected) throw new Error('Changed in another tab');
      localStorage.setItem(key,JSON.stringify(entry));
    });
    $('dialog').close();
    update();
  } catch {
    $('change').textContent = 'Could not save. Check browser storage and reload to see any changes in another tab.';
  }
};
$('export').onclick = () => {
  const records = loadGroup($('group').value);
  const lines = ['Date,Start,People,Collected EUR,Cost EUR,Net EUR'];
  for(const r of records) lines.push([r.date,r.start,Number(r.count),...[r.collected,r.cost,r.collected-r.cost].map(n=>(n/100).toFixed(2))].join(','));
  const a = document.createElement('a');
  a.href = URL.createObjectURL(new Blob([lines.join('\r\n')],{type:'text/csv'}));
  a.download = 'group-sessions.csv';
  a.click();
  setTimeout(()=>URL.revokeObjectURL(a.href),1000);
};
$('cancel').onclick = () => $('dialog').close();
$('close').onclick = () => openClose(view.previous);
$('copy').onclick = async () => {
  const link = view.url.href;
  try { await navigator.clipboard.writeText(link); $('copied').textContent = 'Estimate link copied.'; }
  catch { $('copied').textContent = link; }
};
$('next').onclick = () => {
  const d = new Date($('date').value + 'T12:00Z');
  if (!Number.isFinite(d.getTime())) { $('setup').open = true; return; }
  d.setUTCDate(d.getUTCDate()+7);
  $('date').value = d.toISOString().slice(0,10);
  $('count').value = 0;
  update();
  $('count').focus();
};
$('plus').onclick = () => { $('count').stepUp(); update(); };
$('minus').onclick = () => { $('count').stepDown(); update(); };
fields.forEach(id => $(id).oninput = update);
window.addEventListener("hashchange", () => location.reload());
window.addEventListener('storage', update);
update();
