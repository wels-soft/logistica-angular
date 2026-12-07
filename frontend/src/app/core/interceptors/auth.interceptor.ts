import { HttpErrorResponse, HttpInterceptorFn } from '@angular/common/http';
import { inject } from '@angular/core';
import { Router } from '@angular/router';
import { catchError, retry, throwError, timer } from 'rxjs';
import { AuthService } from '../services/auth.service';

const MUTATING_METHODS = new Set(['POST', 'PUT', 'PATCH', 'DELETE']);

function readCookie(name: string): string | null {
  const prefix = `${name}=`;
  const cookies = document.cookie ? document.cookie.split(';') : [];
  for (const raw of cookies) {
    const trimmed = raw.trim();
    if (trimmed.startsWith(prefix)) {
      return decodeURIComponent(trimmed.substring(prefix.length));
    }
  }
  return null;
}

export const authInterceptor: HttpInterceptorFn = (req, next) => {
  const authService = inject(AuthService);
  const router = inject(Router);

  let headers = req.headers;
  if (MUTATING_METHODS.has(req.method.toUpperCase())) {
    const xsrfToken = readCookie('XSRF-TOKEN');
    if (xsrfToken) {
      headers = headers.set('X-XSRF-TOKEN', xsrfToken);
    }
  }

  const secureReq = req.clone({
    withCredentials: true,
    headers,
  });

  const isIdempotentGet = secureReq.method.toUpperCase() === 'GET';
  const isLoginRequest = secureReq.url.includes('/api/login');

  return next(secureReq).pipe(
    // Reintento automático únicamente para peticiones GET ante fallos transitorios de red o 5xx
    retry({
      count: isIdempotentGet ? 1 : 0,
      delay: (error: HttpErrorResponse) => {
        if (error.status === 0 || error.status >= 500) {
          return timer(400);
        }
        return throwError(() => error);
      },
    }),
    catchError((error: HttpErrorResponse) => {
      if (error.status === 401 && !isLoginRequest) {
        authService.clearLocalSession();
        if (!router.url.startsWith('/login')) {
          void router.navigate(['/login'], {
            queryParams: { expired: '1' },
          });
        }
      }
      return throwError(() => error);
    })
  );
};
