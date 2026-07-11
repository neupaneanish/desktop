import { Component, inject, signal } from '@angular/core';
import { form, FormField } from '@angular/forms/signals';
import { Router, RouterLink } from '@angular/router';

import { initialLogin, Login, loginSchema } from './login';
import { LoginService } from './login.service';

@Component({
  selector: 'app-login',
  imports: [FormField, RouterLink],
  templateUrl: './login.component.html',
  styleUrl: './login.component.scss',
})
export class LoginComponent {
  readonly errorMessage = signal<string | null>(null);
  private loginFormSignal = signal<Login>(initialLogin);

  loginForm = form(this.loginFormSignal, loginSchema);

  private loginService = inject(LoginService);
  private router = inject(Router);

  async onSubmit(event: Event) {
    event.preventDefault();
    this.errorMessage.set(null);

    if (this.loginForm().invalid()) {
      this.loginForm().markAsTouched();
      return;
    }

    try {
      const response = await this.loginService.login(this.loginFormSignal());

      if (!response) {
        this.errorMessage.set('Something went wrong');
        return;
      }

      if (response.twoFactor && !response.verification) {
        await this.router.navigateByUrl('/auth/two-factor', {
          replaceUrl: true,
          state: { session: response.twoFactor },
        });
        return;
      }

      if (response.verification && !response.twoFactor) {
        await this.router.navigateByUrl('/auth/verification', {
          replaceUrl: true,
          state: { session: response.verification },
        });
        return;
      }

      if (!response.twoFactor && !response.verification) {
        await this.router.navigateByUrl('/', { replaceUrl: true });
        return;
      }
    } catch (e: unknown) {
      if (e instanceof Error) {
        this.errorMessage.set(e.message);
      } else {
        this.errorMessage.set('Something went wrong');
      }
    }
  }
}
