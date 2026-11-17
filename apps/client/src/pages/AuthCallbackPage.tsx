import { useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { useNavigate } from "react-router";
import { ButtonLink, Stack, Text } from "@eventsnap/design-system";
import { useAuth } from "../auth/AuthProvider";
import s from "./AuthCallbackPage.module.css";

export function AuthCallbackPage() {
  const { t } = useTranslation();
  const { completeSignIn } = useAuth();
  const navigate = useNavigate();
  const [failed, setFailed] = useState(false);
  const started = useRef(false);

  useEffect(() => {
    if (started.current) return;
    started.current = true;
    completeSignIn().then(
      () => navigate("/", { replace: true }),
      () => setFailed(true),
    );
  }, [completeSignIn, navigate]);

  return (
    <div className={s.page}>
      <Stack gap="4">
        {failed ? (
          <>
            <Text>{t("signIn.callbackError")}</Text>
            <div>
              <ButtonLink to="/sign-in" variant="secondary">
                {t("signIn.backToSignIn")}
              </ButtonLink>
            </div>
          </>
        ) : (
          <Text tone="muted">{t("signIn.finishing")}</Text>
        )}
      </Stack>
    </div>
  );
}
