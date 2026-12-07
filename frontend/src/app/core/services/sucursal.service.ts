import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import { Sucursal, SucursalPayload } from '../models/sucursal.model';

@Injectable({
  providedIn: 'root',
})
export class SucursalService {
  private readonly http = inject(HttpClient);
  private readonly endpoint = `${environment.apiUrl}/sucursales`;

  getAll(): Observable<Sucursal[]> {
    return this.http.get<Sucursal[]>(this.endpoint);
  }

  create(payload: SucursalPayload): Observable<Sucursal> {
    return this.http.post<Sucursal>(this.endpoint, payload);
  }

  update(id: number, payload: SucursalPayload): Observable<Sucursal> {
    return this.http.put<Sucursal>(`${this.endpoint}/${id}`, payload);
  }

  delete(id: number): Observable<{ message: string }> {
    return this.http.delete<{ message: string }>(`${this.endpoint}/${id}`);
  }
}
