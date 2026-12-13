const fs = require('fs');
const vm = require('vm');
const assert = require('assert/strict');
const path = require('path');
process.chdir(path.resolve(__dirname, '..'));
const html=fs.readFileSync('web/index.html','utf8').replaceAll('__SCANNER_AVAILABLE__','false');
const script=[...html.matchAll(/<script(?:\s[^>]*)?>([\s\S]*?)<\/script>/g)].map(m=>m[1]).find(s=>s.includes('const STAT_LABELS'));
const context=vm.createContext({window:{addEventListener(){}},localStorage:{getItem(){return null;}},document:{querySelector(){return null;}},console});
vm.runInContext(script.slice(0,script.lastIndexOf('(async function init()')),context);
const names=Array.from(context.allSetNames());
assert.deepEqual(names.slice(0,2),['赤翼夜曲','星之碑']);
assert.equal(names.filter(x=>x==='星之碑'||x==='赤翼夜曲').length,2);
const info=vm.runInContext('DRIVE_SET_INFO',context);
assert.ok(info['星之碑'].four.includes('20%'));
assert.ok(!info['星之碑'].four.includes('16%'));
assert.ok(info['赤翼夜曲'].four.includes('50%'));
assert.ok(info['赤翼夜曲'].model.includes('不限制暴伤和失衡'));
assert.ok(context.statMapText({DAZE_BONUS:5,SQUAD_SHARP_DMG_BONUS:8}).includes('失衡'));
assert.ok(context.statMapText({FIRE_SHARP_DEF_IGNORE:20}).includes('20%'));
const assets=fs.readFileSync('web/assets/asset-map.js','utf8');
const backend=fs.readFileSync('main.go','utf8');
for(const name of ['星之碑','赤翼夜曲']) {
  assert.ok(backend.includes(`"${name}"`));
  const hit=assets.match(new RegExp(`'${name}': '(/assets/drive-discs/drive-disc-\\d+\\.png)'`));
  assert.ok(hit&&fs.existsSync('web'+hit[1]));
}
console.log('DRIVE_SETS_OK: new set names, ordering, descriptions, reference labels and offline images');
