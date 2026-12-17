from pathlib import Path

root=Path(__file__).parent
source=root/'ui'
import re, base64
version=re.search(r'const Version = "([^"]+)"',(root/'main_windows.go').read_text()).group(1)
html=(source/'shell.html').read_text(encoding='utf-8').replace('<!--__APP_VERSION__-->',version)
html=html.replace('<!--__UPDATES__-->',(source/'updates.html').read_text(encoding='utf-8'))
html=html.replace('<!--__ONBOARDING__-->',(source/'onboarding.html').read_text(encoding='utf-8'))
html=html.replace('<!--__BET_FORM__-->',(source/'entry-form.html').read_text(encoding='utf-8'))
html=html.replace('<!--__ANALYSIS_SECTION__-->',(source/'analysis.html').read_text(encoding='utf-8'))
html=html.replace('<!--__PROFIT_CHART__-->',(source/'profit-chart.html').read_text(encoding='utf-8'))
html=html.replace('<!--__LIVE__-->',(source/'live.html').read_text(encoding='utf-8'))
html=html.replace('<!--__LADDER__-->',(source/'ladder.html').read_text(encoding='utf-8'))
html=html.replace('<!--__STATISTICS__-->',(source/'statistics.html').read_text(encoding='utf-8'))
html=html.replace('<!--__CSV_IMPORT__-->',(source/'csv-import.html').read_text(encoding='utf-8'))
html=html.replace('<!--__STUDIO__-->',(source/'studio.html').read_text(encoding='utf-8'))
for marker,name in [('/*__CSS__*/','style.css'),('/*__CORE__*/','core.js'),('/*__I18N__*/','i18n.js'),('/*__ANALYSIS__*/','analysis.js'),('/*__PROFIT_CHART_JS__*/','profit-chart.js'),('/*__APP__*/','app.js')]:
    content=(source/name).read_text(encoding='utf-8')
    if name == 'core.js':
        content=(source/'odds-core.js').read_text(encoding='utf-8')+'\n'+content
        content=content.replace('/*__EXPANDED_MARKETS__*/null',(root/'internal/storage/market-catalog.json').read_text(encoding='utf-8'))
        content+='\n'+(source/'csv-core.js').read_text(encoding='utf-8')
        content+='\n'+(source/'period-core.js').read_text(encoding='utf-8')+'\n'+(source/'statistics-core.js').read_text(encoding='utf-8')+'\n'+(source/'ladder-core.js').read_text(encoding='utf-8')+'\n'+(source/'live-core.js').read_text(encoding='utf-8')+'\n'+(source/'player-art.js').read_text(encoding='utf-8')+'\n'+(source/'roster-core.js').read_text(encoding='utf-8').replace('/*__NBA_ROSTER__*/null',(source/'data/nba-roster.json').read_text(encoding='utf-8').replace('<','\\u003c').replace('>','\\u003e').replace('&','\\u0026'))
    if name == 'style.css':
        font_data=base64.b64encode((source/'fonts'/'Manrope.ttf').read_bytes()).decode('ascii')
        content+='\n'+(source/'csv-import.css').read_text(encoding='utf-8')
        content+='\n'+(source/'updates.css').read_text(encoding='utf-8')
        content+='\n@font-face{font-family:"AURUM Card";font-style:normal;font-weight:200 800;font-display:block;src:url(data:font/ttf;base64,'+font_data+') format("truetype");}'
        content += '\n' + (source/'appearance.css').read_text(encoding='utf-8')+'\n'+(source/'beta.css').read_text(encoding='utf-8')+'\n'+(source/'select-menus.css').read_text(encoding='utf-8')+'\n'+(source/'ui-chrome.css').read_text(encoding='utf-8')+'\n'+(source/'studio.css').read_text(encoding='utf-8')+'\n'+(source/'tip-cards.css').read_text(encoding='utf-8')+'\n'+(source/'ladder.css').read_text(encoding='utf-8')+'\n'+(source/'live.css').read_text(encoding='utf-8')+'\n'+(source/'roster.css').read_text(encoding='utf-8')
        content+='\n'+(source/'design-themes.css').read_text(encoding='utf-8')+'\n'+(source/'dialog-layout.css').read_text(encoding='utf-8')+'\n'+(source/'statistics.css').read_text(encoding='utf-8')
    if name == 'i18n.js':
        content=content.replace('/*__ENGLISH_CATALOG__*/{}',(source/'en.json').read_text(encoding='utf-8')).replace('/*__ENGLISH_PATTERNS__*/[]',(source/'en-patterns.json').read_text(encoding='utf-8'))
    if name == 'app.js':
        content=content.replace('/*__ENTRY_WORKFLOW_HOOKS__*/',(source/'entry-workflow-hooks.js').read_text(encoding='utf-8'))
        content=(source/'csv-import.js').read_text(encoding='utf-8')+'\n'+(source/'odds-inputs.js').read_text(encoding='utf-8')+'\n'+(source/'period-controls.js').read_text(encoding='utf-8')+'\n'+(source/'statistics.js').read_text(encoding='utf-8')+'\n'+(source/'entry-workflow.js').read_text(encoding='utf-8')+'\n'+(source/'form-examples.js').read_text(encoding='utf-8')+'\n'+(source/'design-themes.js').read_text(encoding='utf-8')+'\n'+(source/'dialog-layout.js').read_text(encoding='utf-8')+'\n'+(source/'updates.js').read_text(encoding='utf-8')+'\n'+(source/'roster.js').read_text(encoding='utf-8')+'\n'+(source/'live.js').read_text(encoding='utf-8')+'\n'+(source/'ladder.js').read_text(encoding='utf-8')+'\n'+(source/'tip-cards.js').read_text(encoding='utf-8')+'\n'+(source/'studio.js').read_text(encoding='utf-8')+'\n'+(source/'ui-surfaces.js').read_text(encoding='utf-8')+'\n'+(source/'date-fields.js').read_text(encoding='utf-8')+'\n'+(source/'ui-chrome.js').read_text(encoding='utf-8')+'\n'+(source/'select-menus.js').read_text(encoding='utf-8')+'\n'+(source/'theme-carousel.js').read_text(encoding='utf-8')+'\n'+(source/'onboarding.js').read_text(encoding='utf-8')+'\n'+(source/'polish.js').read_text(encoding='utf-8')+'\n'+content
    if name == 'analysis.js':
        content=(source/'tab-motion.js').read_text(encoding='utf-8')+'\n'+(source/'analysis-manager.js').read_text(encoding='utf-8')+'\n'+content
        content=content.replace('/*__ANALYSIS_SITES__*/[]',(root/'internal'/'analysis'/'sites.json').read_text(encoding='utf-8'))
    html=html.replace(marker,content)
html=html.replace('</head>','<script>/*__NATIVE_BOOTSTRAP__*/</script></head>')
# The embedded application loads no online scripts, assets, fonts or services.
html=html.replace('<head>','<head><meta http-equiv="Content-Security-Policy" content="default-src \'none\'; script-src \'unsafe-inline\'; style-src \'unsafe-inline\'; img-src data: blob:; font-src data:; connect-src \'none\'; object-src \'none\'; frame-src \'none\'; base-uri \'none\'; form-action \'none\'">',1)
from ui_payload import check_payload
payload_bytes=check_payload(html,(root/'native_bridge.js').read_text(encoding='utf-8'))
(root/'ui.html').write_text(html,encoding='utf-8')
print('Checked WebView2 startup payload:',payload_bytes,'encoded bytes')
print('Desktop UI built:',len(html.encode('utf-8')),'bytes')
