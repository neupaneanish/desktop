import { Component, inject, signal } from '@angular/core';
import { form, FormField, FormRoot } from '@angular/forms/signals';
import { Router, RouterLink } from '@angular/router';

import { gRPC } from '../utils';
import { ForgetPassword, forgetPasswordSchema, initialForgetPassword } from './forgetPassword';
import { ForgetPasswordService } from './forgetPassword.service';

@Component({
  selector: 'app-forget-password',
  imports: [FormField, RouterLink, FormRoot],
  templateUrl: './forgetPassword.component.html',
  styleUrl: './forgetPassword.component.scss',
})
export class ForgetPasswordComponent {
  readonly errorMessage = signal<string | null>(null);
  private forgetPasswordFormSignal = signal<ForgetPassword>(initialForgetPassword);

  forgetPasswordForm = form(this.forgetPasswordFormSignal, forgetPasswordSchema, {
    submission: {
      action: async () => {
        await this.handleSubmit();
      },
    },
  });

  private forgetPasswordService = inject(ForgetPasswordService);
  private router = inject(Router);

  private async handleSubmit() {
    this.errorMessage.set(null);

    const { data, error } = await gRPC(() =>
      this.forgetPasswordService.forgetPassword(this.forgetPasswordFormSignal())
    );

    if (!data && !error) {
      this.errorMessage.set('Something went wrong');
      return;
    }

    if (error) {
      this.errorMessage.set(error.message);
      this.forgetPasswordForm().reset(initialForgetPassword);
      return;
    }

    if (!data || (!data.verification && !data.session)) {
      this.errorMessage.set('Something went wrong');
      return;
    }

    if (data.session && !data.verification) {
      await this.router.navigateByUrl('/auth/verification', {
        replaceUrl: true,
        state: { session: data.session, account: false },
      });
    } else if (data.verification && !data.session) {
      await this.router.navigateByUrl('/auth/verification', {
        replaceUrl: true,
        state: { session: data.verification, account: true },
      });
    } else {
      this.errorMessage.set('An unexpected server response occurred.');
    }
  }
}
