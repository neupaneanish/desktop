import { email, pattern, required, schema } from '@angular/forms/signals';

export interface Login {
  email: string;
  password: string;
}

export const initialLogin: Login = {
  email: '',
  password: '',
};

export const loginSchema = schema<Login>(rootPath => {
  required(rootPath.email, { message: 'Email is required' });
  email(rootPath.email, { message: 'Enter a valid email' });
  required(rootPath.password, { message: 'Password is required' });
  pattern(
    rootPath.password,
    /^(?=.*[a-z])(?=.*[A-Z])(?=.*[0-9])(?=.*[!@#$%^&*(),.?":{}|<>_-]).{8,64}$/,
    { message: 'Enter a valid password' }
  );
});
