# Guest app (phone)

The frontend rules in the root `CLAUDE.md` apply in full. Before writing any styling, read "Frontend rules" there.

- **Screens:** G1–G9 in `eventsnap-mockups/`. The venue screen (G9) is a design-system template.
- **Template:** pages use `PhoneLayout` from the design system. Controls use the `touch` size.
- **Text:** English and Nepali through `react-i18next` keys. Never hard-code text.
- **Uploads:** browser → presigned POST to storage → confirm with the API. Keep that flow in `src/api/`.
