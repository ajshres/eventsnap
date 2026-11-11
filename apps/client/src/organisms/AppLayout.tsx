import { useTranslation } from "react-i18next";
import { Link, Outlet } from "react-router";
import { Button, DesktopLayout, Inline, Text } from "@eventsnap/design-system";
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
          <Link to="/account">{t("nav.account")}</Link>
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
