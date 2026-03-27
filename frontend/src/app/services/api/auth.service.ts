import { HttpClient } from '@angular/common/http';
import { Injectable, signal } from '@angular/core';
import { environment } from '../../../environment/environment';
import { catchError, of, tap } from 'rxjs';

@Injectable({
  providedIn: 'root',
})
export class AuthService {
  private apiUrl = environment.apiUrl;

  isLoggedIn = signal(false);
  username = signal('');

  constructor(private http: HttpClient) {}

  login(username: string, password: string) {
    return this.http
      .post<{
        code: number;
        data: string;
      }>(`${this.apiUrl}/auth/login`, { username, password }, { withCredentials: true })
      .pipe(
        tap((res) => {
          this.isLoggedIn.set(true);
          this.username.set(res.data);
        }),
      );
  }

  register(username: string, password: string) {
    return this.http.post(`${this.apiUrl}/auth/register`, { username, password });
  }

  checkSession() {
    return this.http
      .get<{ code: number; data: string }>(`${this.apiUrl}/checkauth/me`, { withCredentials: true })
      .pipe(
        tap((res) => {
          this.isLoggedIn.set(true);
          this.username.set(res.data);
        }),
        catchError(() => {
          this.isLoggedIn.set(false);
          return of(null);
        }),
      );
  }
}
