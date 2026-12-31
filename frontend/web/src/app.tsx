import type { Settings as LayoutSettings } from '@ant-design/pro-components';
import { SettingDrawer } from '@ant-design/pro-components';
import type { RequestConfig, RunTimeLayoutConfig } from '@umijs/max';
import { getIntl, Link } from '@umijs/max';
import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';
import React from 'react';

dayjs.extend(relativeTime);

import {
  DocLink,
  ErrorBoundary,
  FeedbackBinder,
  Footer,
  LangDropdown,
  OfflineBanner,
  VersionDropdown,
} from '@/components';
import defaultSettings from '../config/defaultSettings';
import Exception403 from './pages/exception/403';
import { errorConfig } from './requestErrorConfig';
import {
  type CurrentUser,
  currentUser,
  logout,
  statusOf,
} from './services/session';

export async function getInitialState(): Promise<{
  settings?: Partial<LayoutSettings>;
  currentUser?: CurrentUser;
  identityError?: boolean;
  settingDrawerOpen?: boolean;
}> {
  let user: CurrentUser | undefined;
  let identityError = false;
  try {
    user = await currentUser();
  } catch (error) {
    identityError = statusOf(error) !== 401;
  }
  return {
    currentUser: user,
    identityError,
    settings: defaultSettings as Partial<LayoutSettings>,
    settingDrawerOpen: false,
  };
}

export const layout: RunTimeLayoutConfig = ({
  initialState,
  setInitialState,
}) => {
  return {
    menuItemRender: (item, dom) => {
      if (item.path) {
        return (
          <Link to={item.path} prefetch>
            {dom}
          </Link>
        );
      }
      return dom;
    },
    actionsRender: () => {
      const localeEnabled =
        (initialState?.settings as { locale?: boolean })?.locale !== false;
      return [
        initialState?.currentUser ? (
          <button
            key="logout"
            type="button"
            onClick={() =>
              void logout().catch(() => window.location.replace('/'))
            }
          >
            {getIntl().formatMessage({ id: 'menu.account.logout' })}
          </button>
        ) : (
          <a key="login" href="/api/v1/sso/login">
            IAM · {getIntl().formatMessage({ id: 'menu.login' })}
          </a>
        ),
        <DocLink key="doc" />,
        <VersionDropdown key="version" />,
        localeEnabled && <LangDropdown key="lang" />,
      ].filter(Boolean);
    },
    avatarProps: {
      title:
        initialState?.currentUser?.displayName ||
        initialState?.currentUser?.userID ||
        (initialState?.identityError
          ? getIntl().formatMessage({ id: 'pages.login.failure' })
          : ''),
    },
    footerRender: () => <Footer />,
    ErrorBoundary,
    menuHeaderRender: undefined,
    unAccessible: <Exception403 />,
    childrenRender: (children) => {
      return (
        <>
          <FeedbackBinder />
          {children}
          <SettingDrawer
            disableUrlParams
            enableDarkTheme
            collapse={initialState?.settingDrawerOpen}
            onCollapseChange={(open) => {
              setInitialState((s) => ({
                ...s,
                settingDrawerOpen: open,
              }));
            }}
            settings={initialState?.settings}
            onSettingChange={(settings) => {
              setInitialState((s) => ({
                ...s,
                settings,
              }));
            }}
          />
        </>
      );
    },
    ...initialState?.settings,
  };
};

export const request: RequestConfig = {
  baseURL: '',
  withCredentials: true,
  ...errorConfig,
};

export function rootContainer(container: React.ReactNode) {
  return (
    <>
      <OfflineBanner />
      <ErrorBoundary>{container}</ErrorBoundary>
    </>
  );
}
