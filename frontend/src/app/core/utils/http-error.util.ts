import { HttpErrorResponse } from '@angular/common/http';

export function extractHttpErrorMessage(err: HttpErrorResponse, fallback: string): string {
  if (err.status === 403) {
    return 'Token de seguridad XSRF inválido o expirado. Recarga e intenta de nuevo.';
  }
  if (err.status === 0) {
    return 'Error de conexión con el servidor.';
  }
  return err.error?.['error'] ?? fallback;
}
