import i18n from 'i18next'
import LanguageDetector from 'i18next-browser-languagedetector'

import {
  INTERFACE_LANGUAGE_OPTIONS,
  convertDetectedLanguage,
  toIntlLocale,
} from '../../src/i18n/languages'

const resources = JSON.parse(document.querySelector('#region-translations').textContent)
const selector = document.querySelector('#language')
const region = document.querySelector('#current-region')
const ip = document.querySelector('#current-ip')
const country = region.dataset.country
const exitIp = ip.textContent.trim()

function renderLanguage() {
  const locale = toIntlLocale(i18n.resolvedLanguage) || 'en'
  document.documentElement.lang = locale
  for (const element of document.querySelectorAll('[data-i18n]')) {
    element.textContent = i18n.t(element.dataset.i18n)
  }
  document.title = `${i18n.t('Service unavailable in this region')} · TokenSheep`
  selector.value = i18n.resolvedLanguage
  region.textContent = i18n.t('Unable to determine')
  if (/^[A-Z]{2}$/.test(country) && !['XX', 'T1'].includes(country)) {
    try {
      const names = new Intl.DisplayNames([locale], { type: 'region', fallback: 'none' })
      region.textContent = names.of(country) || i18n.t('Unable to determine')
    } catch {
      region.textContent = country
    }
  }
  ip.textContent = exitIp || i18n.t('Unable to determine')
  document.querySelector('.language-bar').hidden = false
}

i18n.on('languageChanged', renderLanguage)
i18n.use(LanguageDetector).init({
  resources,
  supportedLngs: INTERFACE_LANGUAGE_OPTIONS.map((language) => language.code),
  fallbackLng: 'en',
  load: 'currentOnly',
  initAsync: false,
  keySeparator: false,
  nsSeparator: false,
  interpolation: { escapeValue: false },
  detection: {
    order: ['localStorage', 'navigator'],
    caches: ['localStorage'],
    convertDetectedLanguage(value) {
      // Preserve the site's saved zhTW code before normalizing browser tags.
      if (Object.hasOwn(resources, value)) return value
      return convertDetectedLanguage(value)
    },
  },
}, renderLanguage)

selector.addEventListener('change', () => {
  i18n.changeLanguage(selector.value)
})
