import dayjs from "dayjs";
import { createI18n } from "vue-i18n";

// NUVORA: só o pt-PT (omissão) e o inglês (recurso) vão no pacote inicial.
// As outras línguas, e os formatos de data do dayjs, são carregados quando
// escolhidos (antes eram todas carregadas em todas as páginas).
import en from "./en.json";
import ptPT from "./pt-pt.json";

type Loader = () => Promise<{ default: unknown }>;

const messageLoaders = import.meta.glob([
  "./*.json",
  "!./en.json",
  "!./pt-pt.json",
]) as Record<string, Loader>;

const dayjsLoaders = import.meta.glob(
  "/node_modules/dayjs/locale/{ar,bg,ca,cs,de,el,en,es,fa,fr,he,hr,hu,is,it,ja,ko,lv,nb,nl,nl-be,pl,pt-br,pt,ro,ru,sk,sv,tr,uk,vi,zh-cn,zh-tw}.js"
) as Record<string, Loader>;

const messages = { en, "pt-pt": ptPT };

async function loadMessages(locale: string) {
  // @ts-expect-error incorrect type when legacy
  if (i18n.global.availableLocales.includes(locale)) return;
  const load = messageLoaders[`./${locale}.json`];
  if (!load) return;
  const mod = await load();
  // @ts-expect-error messages are plain JSON
  i18n.global.setLocaleMessage(locale, mod.default);
}

// dayjs names some locales differently (pt-pt → pt, sv-se → sv, no → nb).
function dayjsName(locale: string) {
  const aliases: Record<string, string> = { no: "nb", "pt-pt": "pt" };
  const candidates = [aliases[locale] ?? locale, locale.split("-")[0]];
  return candidates.find(
    (c) => `/node_modules/dayjs/locale/${c}.js` in dayjsLoaders
  );
}

async function loadDayjs(locale: string) {
  const name = dayjsName(locale);
  if (!name) return;
  await dayjsLoaders[`/node_modules/dayjs/locale/${name}.js`]();
  dayjs.locale(name);
}

export function detectLocale() {
  // locale is an RFC 5646 language tag
  // https://developer.mozilla.org/en-US/docs/Web/API/Navigator/language
  let locale = navigator.language.toLowerCase();
  switch (true) {
    case /^ar\b/.test(locale):
      locale = "ar";
      break;
    case /^bg\b/.test(locale):
      locale = "bg";
      break;
    case /^cs\b/.test(locale):
      locale = "cs";
      break;
    case /^lv\b/.test(locale):
      locale = "lv";
      break;
    case /^he\b/.test(locale):
      locale = "he";
      break;
    case /^hr\b/.test(locale):
      locale = "hr";
      break;
    case /^hu\b/.test(locale):
      locale = "hu";
      break;
    case /^el.*/i.test(locale):
      locale = "el";
      break;
    case /^es\b/.test(locale):
      locale = "es";
      break;
    case /^en\b/.test(locale):
      locale = "en";
      break;
    case /^is\b/.test(locale):
      locale = "is";
      break;
    case /^it\b/.test(locale):
      locale = "it";
      break;
    case /^fr\b/.test(locale):
      locale = "fr";
      break;
    case /^pt-br\b/.test(locale):
      locale = "pt-br";
      break;
    case /^pt-pt\b/.test(locale):
    case /^pt\b/.test(locale):
      locale = "pt-pt";
      break;
    case /^ja\b/.test(locale):
      locale = "ja";
      break;
    case /^zh-tw\b/.test(locale):
      locale = "zh-tw";
      break;
    case /^zh-cn\b/.test(locale):
    case /^zh\b/.test(locale):
      locale = "zh-cn";
      break;
    case /^de\b/.test(locale):
      locale = "de";
      break;
    case /^ro\b/.test(locale):
      locale = "ro";
      break;
    case /^ru\b/.test(locale):
      locale = "ru";
      break;
    case /^pl\b/.test(locale):
      locale = "pl";
      break;
    case /^ko\b/.test(locale):
      locale = "ko";
      break;
    case /^sk\b/.test(locale):
      locale = "sk";
      break;
    case /^tr\b/.test(locale):
      locale = "tr";
      break;
    case /^uk\b/.test(locale):
      locale = "uk";
      break;
    case /^vi\b/.test(locale):
      locale = "vi";
      break;
    case /^sv-se\b/.test(locale):
    case /^sv\b/.test(locale):
      locale = "sv";
      break;
    case /^nl\b/.test(locale):
      locale = "nl";
      break;
    case /^nl-be\b/.test(locale):
      locale = "nl-be";
      break;
    case /^nb\b/.test(locale):
    case /^no\b/.test(locale):
      locale = "no";
      break;

    default:
      locale = "en";
  }

  return locale;
}

// TODO: was this really necessary?
// function removeEmpty(obj: Record<string, any>): void {
//   Object.keys(obj)
//     .filter((k) => obj[k] !== null && obj[k] !== undefined && obj[k] !== "") // Remove undef. and null and empty.string.
//     .reduce(
//       (newObj, k) =>
//         typeof obj[k] === "object"
//           ? Object.assign(newObj, { [k]: removeEmpty(obj[k]) }) // Recurse.
//           : Object.assign(newObj, { [k]: obj[k] }), // Copy value.
//       {}
//     );
// }

export const rtlLanguages = ["he", "ar"];

export const i18n = createI18n({
  // NUVORA: a interface é pt-PT por omissão; o idioma do perfil substitui-o após o login.
  locale: "pt-pt",
  fallbackLocale: "en",
  messages,
  // expose i18n.global for outside components
  legacy: true,
});

export const isRtl = (locale?: string) => {
  // see below
  // @ts-expect-error incorrect type when legacy
  return rtlLanguages.includes(locale || i18n.global.locale.value);
};

export async function setLocale(locale: string) {
  await Promise.all([
    loadMessages(locale).catch(() => undefined),
    loadDayjs(locale).catch(() => undefined),
  ]);
  // according to doc u only need .value if legacy: false but they lied
  // https://vue-i18n.intlify.dev/guide/essentials/scope.html#local-scope-1
  // @ts-expect-error incorrect type when legacy
  i18n.global.locale.value = locale;
}

export function setHtmlLocale(locale: string) {
  const html = document.documentElement;
  html.lang = locale;
  if (isRtl(locale)) html.dir = "rtl";
  else html.dir = "ltr";
}

export default i18n;
