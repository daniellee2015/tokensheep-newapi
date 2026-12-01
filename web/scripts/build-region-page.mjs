import fs from 'node:fs/promises'

import { INTERFACE_LANGUAGE_OPTIONS } from '../src/i18n/languages.ts'

const assets = new URL('../../docs/operations/assets/', import.meta.url)
const template = await fs.readFile(new URL('region-unavailable.template.html', assets), 'utf8')
const keys = [...new Set([...template.matchAll(/data-i18n="([^"]+)"/g)].map((match) => match[1]))]
const resources = {}
const localeFiles = { zhCN: 'zh', zhTW: 'zh-TW' }

function escapeHtml(text) {
  return text.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;').replaceAll('"', '&quot;')
}

for (const { code } of INTERFACE_LANGUAGE_OPTIONS) {
  const file = new URL(`../src/i18n/locales/${localeFiles[code] || code}.json`, import.meta.url)
  const { translation } = JSON.parse(await fs.readFile(file, 'utf8'))
  const selected = {}
  // This key is used only for missing network metadata in the client.
  for (const key of [...keys, 'Unable to determine']) {
    if (!translation[key]) throw new Error(`Missing ${code} translation: ${key}`)
    selected[key] = translation[key]
  }
  resources[code] = { translation: selected }
}

const build = await Bun.build({
  entrypoints: [new URL('region-page/client.js', import.meta.url).pathname],
  target: 'browser',
  format: 'iife',
  minify: true,
})
if (!build.success) throw new AggregateError(build.logs, 'Region page build failed')
const client = await build.outputs[0].text()
const logo = await fs.readFile(new URL('../public/tokensheep-logo.svg', import.meta.url))
let html = template.replaceAll(/(<[^>]+data-i18n="([^"]+)"[^>]*>)(<\/[^>]+>)/g,
  (_match, open, key, close) => open + escapeHtml(resources.zhCN.translation[key]) + close)
html = html
  .replace('@@TITLE@@', escapeHtml(resources.zhCN.translation['Service unavailable in this region']))
  .replace('@@LANGUAGES@@', INTERFACE_LANGUAGE_OPTIONS.map(({ code, label }) => `<option value="${code}">${label}</option>`).join(''))
  .replace('@@LOGO@@', `data:image/svg+xml;base64,${logo.toString('base64')}`)
  .replace('@@TRANSLATIONS@@', JSON.stringify(resources).replaceAll('<', '\\u003c'))
  .replace('@@CLIENT@@', () => client.replaceAll('</script', '<\\/script'))
await fs.writeFile(new URL('region-unavailable.html', assets), html)
console.log(`Built region page: ${Object.keys(resources).length} languages, ${Buffer.byteLength(html)} bytes`)
