import { Service } from '@angular/core';

import { LoginResponse } from '../../../bindings/neupaneanish.com.np/desktop/internal/service';
import { Login } from '../../../bindings/neupaneanish.com.np/desktop/internal/service/externalauthenticationservice';
import { Login as LoginData } from './login';

@Service()
export class LoginService {
  async login(data: LoginData): Promise<LoginResponse | null> {
    return Login({
      email: data.email,
      password: {
        value: data.password,
      },
    });
  }
}
