import { Routes } from '@angular/router';

import { PrivateComponent } from './guards/private/private.component';
import { privateGuard } from './guards/private/private.guard';
import { PublicComponent } from './guards/public/public.component';
import { publicGuard } from './guards/public/public.guard';

export const routes: Routes = [
  {
    path: '',
    component: PrivateComponent,
    canActivate: [privateGuard],
    loadChildren: () =>
      import('./guards/private/private.routes').then(route => route.PRIVATE_ROUTES),
  },
  {
    path: 'auth',
    component: PublicComponent,
    canActivate: [publicGuard],
    loadChildren: () => import('./guards/public/public.routes').then(route => route.PUBLIC_ROUTES),
  },
];
