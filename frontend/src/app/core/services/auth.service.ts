import { HttpClient } from '@angular/common/http';
import { Injectable, computed, inject, signal } from '@angular/core';
import { Router } from '@angular/router';
import { Observable, catchError, finalize, map, of, tap } from 'rxjs';
import { environment } from '../../../environments/environment';
import { AuthUser, LoginRequest } from '../models/auth.model';

const USER_NAME_STORAGE_KEY = 'welssoft_user_name';

@Injectable({
  providedIn: 'root',
})
export class AuthService {
  private readonly http = inject(HttpClient);
  private readonly router = inject(Router);
  private readonly apiUrl = environment.apiUrl;

  private readonly currentUserSignal = signal<AuthUser | null>(null);
  private readonly storedNameSignal = signal<string>(this.readStoredUserName());

  readonly currentUser = this.currentUserSignal.asReadonly();
  readonly displayName = computed(
    () => this.storedNameSignal() || this.currentUserSignal()?.nombre || this.currentUserSignal()?.usuario || 'Usuario'
  );

  /**
   * Envía credenciales al backend. Si tiene éxito, guarda únicamente el nombre
   * del usuario en localStorage para mostrarlo en la barra superior de bienvenida.
   */
  login(credentials: LoginRequest): Observable<AuthUser> {
    return this.http.post<AuthUser>(`${this.apiUrl}/login`, credentials).pipe(
      tap((user) => {
        this.persistUserName(user.nombre || user.usuario);
        this.currentUserSignal.set(user);
      })
    );
  }

  /**
   * Valida la sesión real contra el backend mediante GET /api/me.
   * Nunca confía únicamente en localStorage para autorizar el acceso.
   */
  checkSession(): Observable<AuthUser | null> {
    return this.http.get<AuthUser>(`${this.apiUrl}/me`).pipe(
      tap((user) => {
        this.persistUserName(user.nombre || user.usuario);
        this.currentUserSignal.set(user);
      }),
      catchError(() => {
        this.clearLocalSession();
        return of(null);
      })
    );
  }

  /**
   * Cierra sesión en el backend (destruye sesión en DB y expira cookies)
   * y limpia localStorage antes de redirigir al login.
   */
  logout(): Observable<void> {
    return this.http.post<{ message: string }>(`${this.apiUrl}/logout`, {}).pipe(
      map(() => void 0),
      catchError(() => of(void 0)),
      finalize(() => {
        this.clearLocalSession();
        void this.router.navigate(['/login']);
      })
    );
  }

  clearLocalSession(): void {
    localStorage.removeItem(USER_NAME_STORAGE_KEY);
    this.storedNameSignal.set('');
    this.currentUserSignal.set(null);
  }

  private persistUserName(name: string): void {
    localStorage.setItem(USER_NAME_STORAGE_KEY, name);
    this.storedNameSignal.set(name);
  }

  private readStoredUserName(): string {
    return localStorage.getItem(USER_NAME_STORAGE_KEY) ?? '';
  }
}
