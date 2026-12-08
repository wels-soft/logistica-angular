import { Routes } from '@angular/router';
import { authGuard } from './core/guards/auth.guard';
import { ConductoresComponent } from './pages/conductores/conductores.component';
import { EnviosComponent } from './pages/envios/envios.component';
import { LoginComponent } from './pages/login/login.component';
import { SucursalesComponent } from './pages/sucursales/sucursales.component';
import { VehiculosComponent } from './pages/vehiculos/vehiculos.component';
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
        path: 'conductores',
        component: ConductoresComponent,
      },
      {
        path: 'vehiculos',
        component: VehiculosComponent,
      },
      {
        path: 'envios',
        component: EnviosComponent,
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
