// Main entry point for Budgetus.
import { bootstrapApplication } from '@angular/platform-browser';
import { provideRouter } from '@angular/router';
import {
  getStandardSneatProviders,
  provideAppInfo,
  provideRolesByType,
} from '@sneat/app';
import type { SneatApp } from '@sneat/core';
import { SneatApiBaseUrl } from '@sneat/api';
import { authRoutes } from '@sneat/auth-ui';
import { provideBudgetus } from '@sneat/extension-budgetus';
import { provideContactus } from '@sneat/extension-contactus';
import { App } from './app/app';
import { appRoutes } from './app/app.routes';
import { budgetusAppEnvironmentConfig } from './environments/environment';
import { registerIonicons } from './register-ionicons';

const localApiBaseUrl = (): string | undefined => {
  if (!['localhost', '127.0.0.1'].includes(location.hostname)) return undefined;
  const queryValue = new URLSearchParams(location.search).get('apiBase');
  const value = queryValue ?? sessionStorage.getItem('budgetus.localApiBase');
  if (!value) return undefined;
  let url: URL;
  try {
    url = new URL(value);
  } catch {
    return undefined;
  }
  if (
    !['localhost', '127.0.0.1', 'sneat-api.dev.localhost'].includes(
      url.hostname,
    )
  )
    return undefined;
  const normalized = value.endsWith('/') ? value : `${value}/`;
  if (queryValue) sessionStorage.setItem('budgetus.localApiBase', normalized);
  return normalized;
};
const apiBaseUrl = localApiBaseUrl();
if (apiBaseUrl) {
  const cleanUrl = new URL(location.href);
  cleanUrl.searchParams.delete('apiBase');
  history.replaceState(history.state, '', cleanUrl);
}

bootstrapApplication(App, {
  providers: [
    ...getStandardSneatProviders(budgetusAppEnvironmentConfig),
    ...(apiBaseUrl ? [{ provide: SneatApiBaseUrl, useValue: apiBaseUrl }] : []),
    // Bind the Budgetus contract token (BUDGETUS_SERVICE) to its concrete
    // implementation. The app is the composition root and wires the runtime.
    ...provideBudgetus(),
    ...provideContactus(),
    // `as SneatApp`: Budgetus's appId isn't in @sneat/core's
    // SneatApp union yet. Remove the cast once @sneat/core allows any string
    // (or once the renamed app's id is registered).
    provideAppInfo({ appId: 'budgetus' as SneatApp, appTitle: 'Budgetus.app' }),
    provideRouter([...appRoutes, ...authRoutes]),
    provideRolesByType(undefined),
  ],
}).catch((err) => console.error(err));

registerIonicons();
