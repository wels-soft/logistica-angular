import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import { Envio, EnvioPayload } from '../models/envio.model';

@Injectable({
  providedIn: 'root',
})
export class EnviosService {
  private readonly http = inject(HttpClient);
  private readonly endpoint = `${environment.apiUrl}/envios`;

  getAll(): Observable<Envio[]> {
    return this.http.get<Envio[]>(this.endpoint);
  }

  create(payload: EnvioPayload): Observable<Envio> {
    return this.http.post<Envio>(this.endpoint, payload);
  }

  update(id: number, payload: EnvioPayload): Observable<Envio> {
    return this.http.put<Envio>(`${this.endpoint}/${id}`, payload);
  }

  delete(id: number): Observable<{ message: string }> {
    return this.http.delete<{ message: string }>(`${this.endpoint}/${id}`);
  }
}
