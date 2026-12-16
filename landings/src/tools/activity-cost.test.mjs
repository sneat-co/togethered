import test from 'node:test';
import assert from 'node:assert/strict';
import '../../public/split/quote-v1.js';
import {balance,cents,recordKey} from '../../public/split/records.mjs';

const quote = (count, extras={}) => globalThis.activityQuote({cost:3000, minimum:400, count, ...extras});
test('Caherconlish whole euros, minimum and surplus', () => {
  for (const [players,each,extra] of [[1,3000,0],[6,500,0],[7,500,500],[8,400,200],[10,400,1000]]) {
    assert.equal(quote(players).each, each);
    assert.equal(quote(players).difference, extra);
  }
  assert.equal(quote(6,{cost:3001}).each,600);
  assert.equal(quote(0).each,null);
  assert.equal(quote(7,{fixed:300}).difference,-900);
});
test('exclude overflow and test minimum turnout separately',()=>{
  assert.deepEqual(quote(12,{capacity:8}),{players:8,waiting:4,ready:true,each:400,total:3200,difference:200});
  assert.equal(quote(5,{quorum:6}).ready,false);
  for (const n of [-1,0.5,NaN,Infinity,10001]) assert.throws(()=>quote(n));
  assert.throws(()=>quote(10,{quorum:6,capacity:4}));
});
test('amounts use integer cents, including corrections and deficits',()=>{
  assert.equal(cents('4,2'),420);
  assert.equal(cents('30.01'),3001);
  for(const value of ['','-1','1.001','1e2','Infinity','100001']) assert.throws(()=>cents(value));
  assert.equal(balance([{collected:3500,cost:3000},{collected:3200,cost:3000},{collected:2900,cost:3000}]),600);
});
test('stable session identity scoped to group, day and time',()=>{
  const game={date:'2026-12-22',start:'21:00'};
  const key=recordKey('Social',game);
  assert.equal(key,recordKey(' social ',game));
  assert.notEqual(key,recordKey('other',game));
  assert.notEqual(key,recordKey('Social',{...game,start:'20:00'}));
  assert.throws(()=>recordKey('Social',{...game,date:'2026-02-29'}));
});
