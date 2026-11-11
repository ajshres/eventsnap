import i18next from "i18next";
import { initReactI18next } from "react-i18next";
import en from "./locales/en.json";

export function createI18n(lng?: string) {
  const i18n = i18next.createInstance();
  void i18n.use(initReactI18next).init({
    resources: { en: { translation: en } },
    lng,
    fallbackLng: "en",
    initAsync: false,
    interpolation: { escapeValue: false },
  });
  return i18n;
}
