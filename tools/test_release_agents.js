const fs = require('fs');
const vm = require('vm');
const assert = require('assert/strict');
const path = require('path');
process.chdir(path.resolve(__dirname, '..'));
const html = fs.readFileSync('web/index.html', 'utf8').replaceAll('__SCANNER_AVAILABLE__', 'false');
const script = [...html.matchAll(/<script(?:\s[^>]*)?>([\s\S]*?)<\/script>/g)].map(m => m[1]).find(s => s.includes('const STAT_LABELS'));
const context = vm.createContext({window:{addEventListener(){}}, localStorage:{getItem(){return null;}}, document:{querySelector(){return {value:'',options:[]};}},console});
vm.runInContext(script.slice(0,script.lastIndexOf('(async function init()')), context);
const cs = JSON.parse(fs.readFileSync('web/data/characters.json','utf8'));
const es = JSON.parse(fs.readFileSync('web/data/wengines.json','utf8'));
context.cs=cs; context.es=es;
vm.runInContext('CHARACTERS=cs; WENGINES=es; state={discs:[],setEffects:[]};',context);
const near=(a,b)=>assert.ok(Math.abs(a-b)<1e-8,`${a} != ${b}`);
for (const name of ['赛维里安','挽昼','知更鸟']) {
  const c=cs.find(c=>c.name===name),e=es.find(e=>e.character===name);
  assert.ok(c&&e);
  for(let level=0;level<7;level++)for(let rank=1;rank<=5;rank++) {
    const req=context.requestForMultiPlan({characterName:name,ui:{coreLevel:['0','A','B','C','D','E','F'][level],wEngineName:e.name,wEngineRank:rank},request:{extraStats:{CRIT_RATE:999},combatExtraStats:{CRIT_DMG:999}}},new Set());
    assert.equal(req.baseATK,{赛维里安:858,挽昼:0,知更鸟:675}[name]);
    assert.equal(req.extraStats.BASE_ATK,name==='挽昼'?undefined:713+Math.floor(level/2)*25);
    if(name==='赛维里安') {
      near(req.extraStats.CRIT_DMG||0,[0,9.6,9.6,19.2,19.2,28.8,28.8][level]);
      near(req.extraStats.CRIT_RATE,24);
      near(req.combatExtraStats.CRIT_DMG,30+level*5);
      near(req.combatExtraStats.CRIT_RATE,20+(rank-1)*3);
    } else if(name==='挽昼') {
      assert.equal(req.extraStats.BASE_DEF,446);
      near(req.extraStats.CRIT_RATE||0,level*4.8);
      near(req.combatExtraStats.CRIT_RATE,22+level*3+20+(rank-1)*2);
      near(req.combatExtraStats.FIRE_SHARP_DMG,[10,11.5,13,14.5,16][rank-1]);
      assert.equal(req.combatExtraStats.CRIT_DMG,undefined);
    } else {
      near(req.extraStats.HP_PERCENT,30+[0,6,6,12,12,18,18][level]);
      near(req.combatExtraStats.ELEMENT_DMG,[10,11.7,13.3,15,16.7,18.3,20][level]+[17,19.6,22,24.6,27.2][rank-1]);
      assert.equal(req.combatExtraStats.LACERATION_DMG,undefined);
    }
  }
  const empty=context.requestForMultiPlan({characterName:name,ui:{coreLevel:'0'},request:{}},new Set());
  assert.equal(empty.extraStats.BASE_ATK,undefined);
  assert.equal(empty.extraStats.BASE_DEF,undefined);
  const assets=fs.readFileSync('web/assets/asset-map.js','utf8');
  const hit=assets.match(new RegExp(`'${name}': '(/assets/agents/agent-\\d+\\.png)'`));
  assert.ok(hit&&fs.existsSync('web'+hit[1]));
}
assert.ok(context.statMapText({FIRE_SHARP_DMG:10,DEF_IGNORE:20}).includes('火属性锐化'));
assert.ok(context.statMapText({ROBIN_SQUAD_DEF:1000}).includes('全队防御提升'));
console.log('RELEASE_AGENTS_OK: 3 agents x core 0-F x engine 1-5; no-engine, saved refresh, avatars, reference labels');
