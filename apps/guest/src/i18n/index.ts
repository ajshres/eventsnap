import i18next from "i18next";
import { initReactI18next } from "react-i18next";
import en from "./locales/en.json";
import ne from "./locales/ne.json";

const SUPPORTED_LANGUAGES = ["en", "ne"];

function detectLanguage(): string {
  const prefix = navigator.language.split("-")[0];
  return SUPPORTED_LANGUAGES.includes(prefix) ? prefix : "en";
}

export function createI18n(lng?: string) {
  const i18n = i18next.createInstance();
  void i18n.use(initReactI18next).init({
    resources: {
      en: { translation: en },
      ne: { translation: ne },
    },
    lng: lng ?? detectLanguage(),
    fallbackLng: "en",
    initAsync: false,
    interpolation: { escapeValue: false },
  });
  return i18n;
}
