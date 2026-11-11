import { useTranslation } from "react-i18next";
import { Outlet } from "react-router";
import { Button, DesktopLayout, Inline, Text, TextLink } from "@eventsnap/design-system";
import { useMe } from "../api/me";
import { useAuth } from "../auth/AuthProvider";

export function AppLayout() {
  const { t } = useTranslation();
  const { signOut } = useAuth();
  const { data } = useMe();
  return (
    <DesktopLayout
      headerEnd={
        <Inline gap="3" align="center">
          {data && (
            <Text as="span" size="sm">
              {data.user.email}
            </Text>
          )}
          <TextLink href="/account" variant="nav">
            {t("nav.account")}
          </TextLink>
          <Button variant="outline" onClick={signOut}>
            {t("auth.signOut")}
          </Button>
        </Inline>
      }
    >
      <Outlet />
    </DesktopLayout>
  );
}
