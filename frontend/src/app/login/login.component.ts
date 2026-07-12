import { Component, inject, signal } from '@angular/core';
import { form, FormField, FormRoot } from '@angular/forms/signals';
import { Router, RouterLink } from '@angular/router';

import { gRPC } from '../utils';
import { initialLogin, Login, loginSchema } from './login';
import { LoginService } from './login.service';

@Component({
  selector: 'app-login',
  imports: [FormField, RouterLink, FormRoot],
  templateUrl: './login.component.html',
  styleUrl: './login.component.scss',
})
export class LoginComponent {
  readonly errorMessage = signal<string | null>(null);
  private loginFormSignal = signal<Login>(initialLogin);

  loginForm = form(this.loginFormSignal, loginSchema, {
    submission: {
      action: async () => {
        await this.handleSubmit();
      },
    },
  });

  private loginService = inject(LoginService);
  private router = inject(Router);

  async handleSubmit() {
    this.errorMessage.set(null);

    const { data, error } = await gRPC(() => this.loginService.login(this.loginFormSignal()));

    if (!data && !error) {
      this.errorMessage.set('Something went wrong');
      return;
    }

    if (error) {
      this.errorMessage.set(error.message);
      this.loginForm().reset(initialLogin);
      return;
    }

    if (!data) {
      this.errorMessage.set('Something went wrong');
      return;
    }

    if (data.twoFactor && !data.verification) {
      await this.router.navigateByUrl('/auth/two-factor', {
        replaceUrl: true,
        state: { session: data.twoFactor },
      });
    } else if (data.verification && !data.twoFactor) {
      await this.router.navigateByUrl('/auth/account-verification', {
        replaceUrl: true,
        state: { session: data.verification },
      });
    } else if (!data.twoFactor && !data.verification) {
      await this.router.navigateByUrl('/', { replaceUrl: true });
    } else {
      this.errorMessage.set('An unexpected server response occurred.');
    }
  }
}
