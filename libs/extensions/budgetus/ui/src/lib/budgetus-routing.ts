import { Route } from '@angular/router';
import { BudgetEntryStore } from './entries/budget-entry-store';
import { BudgetOutlookService } from './entries/budget-outlook.service';
// import {AuthGuard} from '../../services/auth-guard.service';
// import {guardRoute} from '../../utils/guard-route';

export const budgetusRoutes: Route[] = [
  {
    // The Budget tab (budget-tab-mvp.md): a read-model rollup of derived
    // budget line items. Reachable from the space menu ("Budget" item,
    // BudgetusSpaceMenuComponent) alongside the existing "Lists" item.
    path: 'budget',
    // Resolve authenticated services from the session ancestor, not the public root.
    providers: [BudgetEntryStore, BudgetOutlookService],
    data: { title: 'Budget' },
    loadComponent: () =>
      import('./pages/budget/budget-page.component').then(
        (m) => m.BudgetPageComponent,
      ),
  },
  {
    path: 'new-entry',
    // Resolve authenticated services from the session ancestor, not the public root.
    providers: [BudgetEntryStore, BudgetOutlookService],
    data: { title: 'Add known item' },
    loadComponent: () =>
      import('./pages/budget-entry/budget-entry-form-page.component').then(
        (m) => m.BudgetEntryFormPageComponent,
      ),
  },
  {
    path: 'entry/:entryID/edit',
    // Resolve authenticated services from the session ancestor, not the public root.
    providers: [BudgetEntryStore, BudgetOutlookService],
    data: { title: 'Correct known item' },
    loadComponent: () =>
      import('./pages/budget-entry/budget-entry-form-page.component').then(
        (m) => m.BudgetEntryFormPageComponent,
      ),
  },
  {
    path: 'entry/:entryID',
    // Resolve authenticated services from the session ancestor, not the public root.
    providers: [BudgetEntryStore, BudgetOutlookService],
    data: { title: 'Known item' },
    loadComponent: () =>
      import('./pages/budget-entry/budget-entry-page.component').then(
        (m) => m.BudgetEntryPageComponent,
      ),
  },
  {
    path: 'lists',
    data: { title: 'Lists' },
    // canActivate: [AuthGuard],
    loadComponent: () =>
      import('./pages/lists/lists-page.component').then(
        (m) => m.ListsPageComponent,
      ),
    // ...guardRoute,
  },
  {
    path: 'list/:listType/:listID',
    data: { title: 'List' },
    // canActivate: [AuthGuard],
    loadComponent: () =>
      import('./pages/list/list-page.component').then(
        (m) => m.ListPageComponent,
      ),
  },
  // {   // TODO: How not to list dynamic components in routes?
  // 	path: 'new-list-dialog',
  // 	loadChildren: () => import('./pages/lists/new-list-dialog.module')
  // 		.then(m => m.NewListDialogModule),
  // 	// ...guardRoute,
  // },
  // {
  // 	path: 'list/:id',
  // 	// canActivate: [AuthGuard],
  // 	loadChildren: () => import('./pages/list/list.module')
  // 		.then(m => m.ListPageModule),
  // },
  // {
  // 	path: 'recipe',
  // 	// canActivate: [AuthGuard],
  // 	loadChildren: () => import('./pages/list/list.module')
  // 		.then(m => m.ListPageModule),
  // },
  // {
  // 	path: 'recipe/:id',
  // 	// canActivate: [AuthGuard],
  // 	loadChildren: () => import('./pages/list/list.module')
  // 		.then(m => m.ListPageModule),
  // },
  // {
  // 	path: 'recipes',
  // 	// canActivate: [AuthGuard],
  // 	loadChildren: () => import('./pages/list/list.module')
  // 		.then(m => m.ListPageModule),
  // },
  // {
  // 	path: 'rspv',
  // 	// canActivate: [AuthGuard],
  // 	loadChildren: () => import('./pages/list/list.module')
  // 		.then(m => m.ListPageModule),
  // },
  // {
  // 	path: 'buy',
  // 	// canActivate: [AuthGuard],
  // 	loadChildren: () => import('./pages/list/list.module')
  // 		.then(m => m.ListPageModule),
  // 	// ...guardRoute,
  // },
  // {
  // 	path: 'do',
  // 	// canActivate: [AuthGuard],
  // 	loadChildren: () => import('./pages/list/list.module')
  // 		.then(m => m.ListPageModule),
  // 	// ...guardRoute,
  // },
  // {
  // 	path: 'movie-info',
  // 	loadChildren: () => import('sneat-shared/extensions/budgetus/pages/movie-info/movie-info-page.module')
  // 		.then(m => m.MovieInfoPageModule),
  // },
];
