import { useState, type FormEvent } from "react";
import { useTranslation } from "react-i18next";
import { useNavigate, useParams } from "react-router";
import type { Schemas } from "@eventsnap/api-client";
import { Button, ButtonLink, FormField, Heading, OptionCardGroup, Stack, Text } from "@eventsnap/design-system";
import { useAdminPlans, useAdminTenants, useUpdateTenantEntitlements } from "../api/admin";
import s from "./AdminAccountLimitsPage.module.css";

type Ent = Schemas["Entitlements"];
type Key = keyof Ent;

const FIELDS: { key: Key; min: number; max: number; hint?: true }[] = [
  { key: "maxEvents", min: 0, max: 1000, hint: true },
  { key: "photosPerGuest", min: 1, max: 1000 },
  { key: "videosPerGuest", min: 0, max: 200 },
  { key: "photoMaxMb", min: 1, max: 100 },
  { key: "videoMaxMb", min: 1, max: 2048 },
  { key: "eventCapGb", min: 1, max: 1000 },
  { key: "retentionDays", min: 1, max: 3650 },
  { key: "windowDays", min: 1, max: 365 },
  { key: "liveWallMax", min: 0, max: 10000, hint: true },
];

const PRESET_IDS = ["free", "pro", "premium"] as const;
type Values = Record<Key, string>;

const toValues = (e: Ent): Values =>
  Object.fromEntries(FIELDS.map(({ key }) => [key, String(e[key])])) as Values;

export function AdminAccountLimitsPage() {
  const { tenantId = "" } = useParams();
  const tenants = useAdminTenants();
  const plans = useAdminPlans();
  const tenant = tenants.data?.find((x) => x.id === tenantId);
  if (!tenant || !plans.data) return null;
  return <LimitsForm tenantId={tenantId} email={tenant.ownerEmail} plan={tenant.plan} entitlements={tenant.entitlements} presets={plans.data} />;
}

function LimitsForm({
  tenantId,
  email,
  plan: initialPlan,
  entitlements,
  presets,
}: {
  tenantId: string;
  email: string;
  plan: string;
  entitlements: Ent;
  presets: Schemas["PlanPreset"][];
}) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const update = useUpdateTenantEntitlements(tenantId);
  const [plan, setPlan] = useState(initialPlan);
  const [values, setValues] = useState<Values>(toValues(entitlements));
  const [errors, setErrors] = useState<Partial<Record<Key, string>>>({});
  const [serverError, setServerError] = useState<string | null>(null);

  const presetOf = (id: string) => presets.find((p) => p.id === id)?.entitlements;

  const options = [
    ...PRESET_IDS.map((id) => {
      const e = presetOf(id);
      return {
        value: id,
        title: t(`admin.accounts.plan.${id}`),
        description: e ? t("admin.limits.planSummary", { events: e.maxEvents, photos: e.photosPerGuest }) : "",
      };
    }),
    { value: "custom", title: t("admin.accounts.plan.custom"), description: t("admin.limits.customDescription") },
  ];

  function choosePlan(id: string) {
    setPlan(id);
    setErrors({});
    const e = presetOf(id);
    if (e) setValues(toValues(e));
  }

  function edit(key: Key, value: string) {
    setPlan("custom");
    setValues((v) => ({ ...v, [key]: value }));
  }

  function onSubmit(ev: FormEvent) {
    ev.preventDefault();
    setServerError(null);
    const next: Partial<Record<Key, string>> = {};
    const parsed = {} as Ent;
    for (const { key, min, max } of FIELDS) {
      const raw = values[key].trim();
      const n = Number(raw);
      if (raw === "" || !Number.isInteger(n) || n < min || n > max) {
        next[key] = t("admin.limits.range", { min, max });
      } else parsed[key] = n;
    }
    setErrors(next);
    if (Object.keys(next).length > 0) return;
    const body: Schemas["EntitlementsUpdate"] =
      plan === "custom" ? { plan: "custom", entitlements: parsed } : { plan: plan as "free" | "pro" | "premium" };
    update.mutate(body, {
      onSuccess: () => void navigate("/admin/accounts"),
      onError: (err) => setServerError(err.message),
    });
  }

  return (
    <div className={s.page}>
      <form className={s.form} onSubmit={onSubmit} noValidate>
        <Stack gap="6">
          <Heading level={1}>{email}</Heading>
          <OptionCardGroup
            legend={t("admin.limits.plan")}
            name="plan"
            options={options}
            value={plan}
            onChange={choosePlan}
          />
          <div className={s.fields}>
            {FIELDS.map(({ key, hint }) => (
              <FormField
                key={key}
                label={t(`admin.limits.field.${key}`)}
                type="number"
                inputMode="numeric"
                value={values[key]}
                onChange={(e) => edit(key, e.target.value)}
                hint={hint ? t("admin.limits.unlimitedHint") : undefined}
                error={errors[key]}
              />
            ))}
          </div>
          {serverError && (
            <Text tone="danger" role="alert">
              {serverError}
            </Text>
          )}
          <div className={s.actions}>
            <Button type="submit" loading={update.isPending}>
              {t("admin.limits.save")}
            </Button>
            <ButtonLink to="/admin/accounts" variant="secondary">
              {t("admin.limits.cancel")}
            </ButtonLink>
          </div>
        </Stack>
      </form>
    </div>
  );
}
