const fs = require('node:fs')
const ts = require('typescript')
const test = require('node:test')
const assert = require('node:assert/strict')
function load() {
 const file = require.resolve('../miniprogram/pages/chat-detail/session-page.ts')
 const source = ts.createSourceFile(file, fs.readFileSync(file, 'utf8'), ts.ScriptTarget.Latest, true)
 const names = new Set(['_withServerHubCards', '_applyServerFunctionCard', '_rememberServerHubCard'])
 const methods = []
 function visit(n) { if(ts.isMethodDeclaration(n) && names.has(n.name.getText(source))) methods.push(n.getText(source)); ts.forEachChild(n, visit) }
 visit(source)
 const utils = {exports:{}}
 const compile = s => ts.transpileModule(s, {compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText
 new Function('exports', compile(fs.readFileSync(require.resolve('../miniprogram/utils/hub-function-card.ts'),'utf8')))(utils.exports)
 return new Function(...Object.keys(utils.exports), compile(`const page={${methods.join(',')}}`)+';return page')(...Object.values(utils.exports))
}
test('重复产品卡在当前回复后显示，打字机旧快照不能把它移回历史', () => {
 const page = {...load(), _serverHubCards:[], _liveDecisionCardTimes:{}, data:{messages:[]},
  setData(patch, cb){Object.assign(this.data,patch);cb?.()}, _scheduleMessageListViewportSync(){} }
 const raw = {card_kind:'decision',card_id:'same-product',title:'继续整理吗',options:[{option_id:'yes',label:'继续'},{option_id:'no',label:'暂不'}]}
 page._applyServerFunctionCard(raw)
 const oldCard = page.data.messages[0]
 page._liveDecisionCardTimes = {}
 const snapshot = [oldCard,{role:'user',msgKey:'new-question'},{role:'ai',msgKey:'new-answer'}]
 page.data.messages = snapshot
 page._applyServerFunctionCard(raw)
 assert.deepEqual(page.data.messages.map(m=>m.msgKey),['new-question','new-answer',oldCard.msgKey])
 const redraw = page._withServerHubCards(snapshot)
 assert.deepEqual(redraw.map(m=>m.msgKey),['new-question','new-answer',oldCard.msgKey])
 assert.equal(redraw.filter(m=>m.role==='hub_card').length,1)
})
