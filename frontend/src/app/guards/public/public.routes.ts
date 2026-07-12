import { Routes } from '@angular/router';

import { ForgetPasswordComponent } from '../../forgetPassword/forgetPassword.component';
import { LoginComponent } from '../../login/login.component';

export const PUBLIC_ROUTES: Routes = [
  {
    path: 'login',
    component: LoginComponent,
    title: 'Login',
  },
  {
    path: 'forget-password',
    component: ForgetPasswordComponent,
    title: 'Forget Password',
  },
];
