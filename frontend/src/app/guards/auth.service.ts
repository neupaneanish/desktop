import { computed, Service, signal } from '@angular/core';
import { Events } from '@wailsio/runtime';

@Service()
export class AuthService {
  private authenticated = signal<boolean>(false);

  readonly isAuthenticated = computed(() => this.authenticated());

  constructor() {
    this.event();
  }

  private event() {
    Events.On('authentication', event => {
      const isAuth = event.data as boolean;
      this.authenticated.set(isAuth);
    });
  }
}
