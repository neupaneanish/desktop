import { email, required, schema } from '@angular/forms/signals';

export interface ForgetPassword {
  email: string;
}

export const initialForgetPassword: ForgetPassword = {
  email: '',
};

export const forgetPasswordSchema = schema<ForgetPassword>(rootPath => {
  required(rootPath.email, { message: 'Email is required' });
  email(rootPath.email, { message: 'Enter a valid email' });
});
