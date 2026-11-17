import { useTranslation } from "react-i18next";
import { useLocation, useNavigate } from "react-router";
import {
  AuthLayout,
  Button,
  Heading,
  SignInProviders,
  Stack,
  Text,
} from "@eventsnap/design-system";
import { useAuth } from "../auth/AuthProvider";
import s from "./SignInPage.module.css";

export function SignInPage({ devSignIn }: { devSignIn: boolean }) {
  const { t } = useTranslation();
  const { signIn, signInWith } = useAuth();
  const location = useLocation();
  const emailRequired =
    (location.state as { emailRequired?: boolean } | null)?.emailRequired ===
    true;
  const navigate = useNavigate();
  // import.meta.env.DEV is a build-time constant, so production bundles drop the dev branch and its tokens.
  const showDev = import.meta.env.DEV && devSignIn;

  const devSignInAs = (token: string) => {
    signIn(token);
    navigate("/", { replace: true });
  };

  return (
    <AuthLayout
      brand={{
        wordmark: t("brand.wordmark"),
        tagline: t("signIn.tagline"),
        subline: t("signIn.subline"),
        footnote: t("signIn.footnote"),
      }}
    >
      <div className={s.content}>
        <Stack gap="6">
          <Stack gap="2">
            <Heading level={1} size="h1">
              {t("signIn.title")}
            </Heading>
            <Text tone="muted">{t("signIn.lead")}</Text>
          </Stack>
          {emailRequired && (
            <Text role="alert">{t("signIn.emailRequired")}</Text>
          )}
          {showDev && (
            <Stack gap="3">
              <Button size="lg" block onClick={() => devSignInAs("dev-admin")}>
                {t("signIn.devAdmin")}
              </Button>
              <Button size="lg" block onClick={() => devSignInAs("dev-client")}>
                {t("signIn.devClient")}
              </Button>
            </Stack>
          )}
          <SignInProviders
            onSelect={(id) => void signInWith(id)}
            providers={[
              { id: "google", label: t("signIn.google") },
              { id: "facebook", label: t("signIn.facebook") },
              { id: "microsoft", label: t("signIn.microsoft") },
            ]}
          />
          <Text size="sm" tone="muted">
            {t("signIn.legal")}
          </Text>
        </Stack>
      </div>
    </AuthLayout>
  );
}
