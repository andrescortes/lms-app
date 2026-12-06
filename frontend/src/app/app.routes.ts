import { Routes } from '@angular/router';
import { authGuard, guestGuard } from './core/guards/auth.guard';

export const routes: Routes = [
  {
    path: '',
    pathMatch: 'full',
    redirectTo: 'dashboard',
  },
  {
    path: 'login',
    canActivate: [guestGuard],
    loadComponent: () =>
      import('./features/auth/login/login.component').then((m) => m.LoginComponent),
  },
  {
    path: 'register',
    canActivate: [guestGuard],
    loadComponent: () =>
      import('./features/auth/register/register.component').then((m) => m.RegisterComponent),
  },
  {
    path: 'dashboard',
    canActivate: [authGuard],
    loadComponent: () =>
      import('./features/dashboard/dashboard.component').then((m) => m.DashboardComponent),
  },
  {
    // Lazy, sign-in-protected lesson player (FR-011, US1 player half).
    path: 'learning/:lessonId',
    canActivate: [authGuard],
    loadComponent: () =>
      import('./features/learning/lesson-player.component').then((m) => m.LessonPlayerComponent),
  },
  {
    // Lazy, sign-in-protected A1 learning catalog (FR-011, US2).
    path: 'learning',
    canActivate: [authGuard],
    loadComponent: () =>
      import('./features/learning/learning-catalog.component').then((m) => m.LearningCatalogComponent),
  },
  {
    path: '**',
    redirectTo: 'dashboard',
  },
];
