// Static string-template compilation. This does not launch or control a browser.
import fs from 'node:fs';
import path from 'node:path';
import vm from 'node:vm';

const sourceRoot = process.argv[2];
if (!sourceRoot) throw new Error('Expected site source directory');
const source = JSON.parse(fs.readFileSync(path.join(sourceRoot, 'locales/source.json'), 'utf8'));
const locales = JSON.parse(fs.readFileSync(path.join(sourceRoot, 'locales.json'), 'utf8'));
const contentContext = {window: {}};
vm.runInNewContext(fs.readFileSync(path.join(sourceRoot, 'content.js'), 'utf8'), contentContext, {timeout: 5000});
const english = contentContext.window.FastMDContent.en;
english.nav.language = 'English';
const content = {en: english};
const ui = {en: Object.fromEntries(Object.keys(source.ui).map(key => [key, key]))};
const translations = {};
for (const locale of locales) {
  if (locale.code === 'en') continue;
  const translated = JSON.parse(fs.readFileSync(path.join(sourceRoot, 'locales', locale.code + '.json'), 'utf8'));
  for (const section of ['content', 'ui', 'diagrams']) {
    const wanted = Object.keys(source[section]).sort();
    if (JSON.stringify(Object.keys(translated[section]).sort()) !== JSON.stringify(wanted)) {
      throw new Error('Translation keys differ: ' + locale.code + '/' + section);
    }
    if (Object.values(translated[section]).some(value => typeof value !== 'string' || !value.trim())) {
      throw new Error('Empty translation: ' + locale.code + '/' + section);
    }
  }
  const localized = JSON.parse(JSON.stringify(english));
  localized.nav.language = locale.name;
  for (const [field, value] of Object.entries(translated.content)) {
    const parts = field.split('.');
    let target = localized;
    for (const part of parts.slice(0, -1)) target = target[part];
    target[parts.at(-1)] = value;
  }
  translations[locale.code] = translated;
  content[locale.code] = localized;
  ui[locale.code] = translated.ui;
}
// Navigation labels come from the same localized content catalogue, rather
// than falling back to English when the Go layout renders shared navigation.
for (const locale of locales) {
  for (const [key, englishLabel] of Object.entries(english.nav)) {
    if (key !== 'language') ui[locale.code][englishLabel] = content[locale.code].nav[key];
  }
}

const assets = {logo: '/static/logo.svg'};
for (const locale of locales) {
  for (const key of ['home', 'connect', 'mcp', 'cli', 'api', 'report', 'status', 'handoff']) {
    for (const layout of ['desktop', 'mobile']) {
      assets[`${key}.${locale.code}.${layout}`] = `/static/diagrams/${key}-${locale.code}-${layout}.svg`;
    }
  }
}
const context = {
  window: {
    FastMDAssets: assets,
    FastMDContent: content,
    FastMDLocales: Object.fromEntries(locales.map(locale => [locale.code, locale])),
    FastMDTranslations: Object.fromEntries(Object.entries(ui).filter(([locale]) => locale !== 'en')),
  },
};
vm.runInNewContext(fs.readFileSync(path.join(sourceRoot, 'views.js'), 'utf8'), context, {timeout: 5000});
const keys = [
  '/', '/connect', '/mcp', '/cli', '/api', '/solutions',
  '/solutions/report', '/solutions/status', '/solutions/handoff', '/examples',
  '/docs', '/docs/quickstart', '/docs/auth', '/docs/mcp', '/docs/cli',
  '/docs/api', '/docs/limits', '/docs/errors',
  '/read/report', '/read/status', '/read/handoff',
];
const pages = [];
for (const locale of locales) {
  for (const key of keys) {
    const page = context.window.FastMDRenderer.render(locale.code, key);
    pages.push({key, locale: locale.code, ...page, noindex: key === '/examples' || key.startsWith('/read/')});
  }
}
process.stdout.write(JSON.stringify({locales, ui, pages, english, source, translations}));
