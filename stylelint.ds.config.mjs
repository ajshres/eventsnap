// Design-system CSS may style freely, but breakpoints are still named (ADR 0005).
import { mediaRule } from "./stylelint.config.mjs";

/** @type {import("stylelint").Config} */
export default { rules: { ...mediaRule } };
