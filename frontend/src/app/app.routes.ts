import { Routes } from '@angular/router';
import { authGuard } from './core/guards/auth.guard';
import { LoginComponent } from './pages/login/login.component';
import { SucursalesComponent } from './pages/sucursales/sucursales.component';
import { MainLayoutComponent } from './shared/layouts/main-layout/main-layout.component';

export const routes: Routes = [
  {
    path: 'login',
    component: LoginComponent,
  },
  {
    path: '',
    component: MainLayoutComponent,
    canActivate: [authGuard],
    children: [
      {
        path: 'sucursales',
        component: SucursalesComponent,
      },
      {
        path: '',
        pathMatch: 'full',
        redirectTo: 'sucursales',
      },
    ],
  },
  {
    path: '**',
    redirectTo: 'sucursales',
  },
];
