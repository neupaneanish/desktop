import { Service } from '@angular/core';

import { ForgetPasswordResponse } from '../../../bindings/neupaneanish.com.np/desktop/internal/service';
import { ForgetPassword } from '../../../bindings/neupaneanish.com.np/desktop/internal/service/externalauthenticationservice';
import { ForgetPassword as Data } from './forgetPassword';

@Service()
export class ForgetPasswordService {
  async forgetPassword(data: Data): Promise<ForgetPasswordResponse | null> {
    return ForgetPassword({
      email: data.email,
    });
  }
}
