# Glossary

Domain terms as used in code, docs and UI. When a term changes, change it here first.

| Term | Meaning |
|---|---|
| **Host** | The person who creates and runs events. Uses the client app. Also called the "client" in folder names (`apps/client`). |
| **Guest** | Someone at an event who uploads photos and videos from their phone through the guest app. No account. |
| **Event** | A gathering (wedding, birthday, …) that collects uploads. Belongs to one tenant. Free accounts can have up to 2 events. |
| **Tenant** | The account that owns events. Part of every storage key (`tenants/{tenant}/…`). |
| **PIN** | The short code a host gives guests to enter an event. Wrong attempts are limited per device. |
| **Upload** | One file a guest sends. Begun with a presigned POST ticket, then confirmed by the API. |
| **Ticket** | The short-lived presigned POST (URL plus form fields) that lets the browser upload straight to storage. |
| **Confirm** | The API check that an upload arrived and is within the size limit. Oversized files are deleted. |
| **Open / Closed** | Whether an event currently accepts uploads. |
| **Limit** | A plan cap: events per account, uploads per guest, or storage per event. |
| **Plan** | A named set of limits: Free, Pro or Premium (ADR 0018). A tenant's limits are copied from its plan; an admin can also set them by hand, which makes the plan Custom. |
| **Identity** | One way a user signs in (Google, Facebook or Outlook), stored on the user. Several identities with the same verified email are one account (ADR 0019). |
| **Entitlements** | A tenant's own copy of its limits, read whenever a limit is checked. Only admins change them. |
| **Live wall** | The venue screen showing approved uploads during the event (G9). |
| **Moderator** | A helper who approves or hides uploads for the live wall (G8). |
| **Print layouts** | Printable QR material: A6 table card, A4 welcome sign, sticker sheet, Nepali table card (P1–P4). |
| **Retention** | Free events keep photos for 90 days after the event date. Hosts are emailed 14 and 3 days before deletion. |
