import assert from 'node:assert/strict'
import fs from 'node:fs/promises'
import test from 'node:test'

import { JSDOM } from 'jsdom'

const html = await fs.readFile(new URL('../../../../docs/operations/assets/region-unavailable.html', import.meta.url), 'utf8')

function openPage({ saved, languages = ['en-US'], country = 'CN', ip = '203.0.113.42', storageDenied = false, scripts = true } = {}) {
  const rendered = html
    .replaceAll('[[TS .Req.Header.Get "CF-IPCountry" | html TS]]', country)
    .replaceAll('[[TS .Req.Header.Get "CF-Connecting-IP" | html TS]]', ip)
  return new JSDOM(rendered, {
    url: 'https://free.tokensheep.fun/',
    runScripts: scripts ? 'dangerously' : 'outside-only',
    beforeParse(window) {
      Object.defineProperty(window.navigator, 'languages', { value: languages })
      Object.defineProperty(window.navigator, 'language', { value: languages[0] })
      if (saved) window.localStorage.setItem('i18nextLng', saved)
      if (storageDenied) Object.defineProperty(window, 'localStorage', { get() { throw new window.DOMException('Storage unavailable', 'SecurityError') } })
    },
  })
}

test('all seven language choices translate the page and persist the site language preference', () => {
  const page = openPage()
  const { document, Event, localStorage } = page.window
  const selector = document.querySelector('#language')
  const resources = JSON.parse(document.querySelector('#region-translations').textContent)
  assert.equal(selector.options.length, 7)
  for (const option of selector.options) {
    selector.value = option.value
    selector.dispatchEvent(new Event('change'))
    for (const element of document.querySelectorAll('[data-i18n]')) {
      assert.equal(element.textContent, resources[option.value].translation[element.dataset.i18n])
    }
    assert.equal(localStorage.getItem('i18nextLng'), option.value)
    assert.equal(document.title, `${resources[option.value].translation['Service unavailable in this region']} · TokenSheep`)
  }
  page.window.close()
})

test('saved traditional Chinese takes priority over the browser and survives reload', () => {
  const page = openPage({ saved: 'zhTW', languages: ['en-US'] })
  assert.equal(page.window.document.documentElement.lang, 'zh-TW')
  assert.equal(page.window.document.querySelector('#title').textContent, '目前地區暫不提供服務')
  const reloaded = openPage({ saved: page.window.localStorage.getItem('i18nextLng') })
  assert.equal(reloaded.window.document.documentElement.lang, 'zh-TW')
  page.window.close()
  reloaded.window.close()
})

test('browser regional language tags resolve to supported interface languages', () => {
  for (const [language, expected] of [['zh-CN', 'zh-CN'], ['zh-Hant-HK', 'zh-TW'], ['fr-CA', 'fr'], ['ja-JP', 'ja'], ['de-DE', 'en']]) {
    const page = openPage({ languages: [language] })
    assert.equal(page.window.document.documentElement.lang, expected, language)
    page.window.close()
  }
})

test('network region and IP come from the request and do not change with interface language', () => {
  const page = openPage({ saved: 'zhCN', country: 'US', ip: '2001:db8::42' })
  const { document, Event } = page.window
  assert.equal(document.querySelector('#current-region').textContent, '美国')
  assert.equal(document.querySelector('#current-ip').textContent, '2001:db8::42')
  assert.equal(document.querySelector('#title').textContent, '当前地区暂不提供服务')
  document.querySelector('#language').value = 'en'
  document.querySelector('#language').dispatchEvent(new Event('change'))
  assert.equal(document.querySelector('#current-region').textContent, 'United States')
  assert.equal(document.querySelector('#current-ip').textContent, '2001:db8::42')
  page.window.close()
})

test('unknown network metadata stays explicit and translates after a language change', () => {
  for (const country of ['', 'XX', 'T1']) {
    const page = openPage({ country, ip: '' })
    const { document, Event } = page.window
    assert.equal(document.querySelector('#current-region').textContent, 'Unable to determine')
    assert.equal(document.querySelector('#current-ip').textContent, 'Unable to determine')
    document.querySelector('#language').value = 'zhCN'
    document.querySelector('#language').dispatchEvent(new Event('change'))
    assert.equal(document.querySelector('#current-region').textContent, '无法识别')
    assert.equal(document.querySelector('#current-ip').textContent, '无法识别')
    page.window.close()
  }
})

test('language detection and switching work when browser storage is unavailable', () => {
  const page = openPage({ storageDenied: true, languages: ['ja-JP'] })
  assert.equal(page.window.document.documentElement.lang, 'ja')
  page.window.document.querySelector('#language').value = 'fr'
  page.window.document.querySelector('#language').dispatchEvent(new page.window.Event('change'))
  assert.equal(page.window.document.documentElement.lang, 'fr')
  page.window.close()
})

test('without JavaScript the region notice and request metadata remain readable', () => {
  const page = openPage({ scripts: false, country: 'SG' })
  const { document } = page.window
  assert.equal(document.querySelector('#title').textContent, '当前地区暂不提供服务')
  assert.equal(document.querySelector('#current-region').textContent, 'SG')
  assert.equal(document.querySelector('#current-ip').textContent, '203.0.113.42')
  assert.equal(document.querySelector('.language-bar').hidden, true)
  assert.match(document.querySelector('noscript').textContent, /Service unavailable in this region/)
  page.window.close()
})
