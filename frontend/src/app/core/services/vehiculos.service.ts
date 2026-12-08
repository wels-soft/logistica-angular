import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import { Vehiculo, VehiculoPayload } from '../models/vehiculo.model';

@Injectable({
  providedIn: 'root',
})
export class VehiculosService {
  private readonly http = inject(HttpClient);
  private readonly endpoint = `${environment.apiUrl}/vehiculos`;

  getAll(): Observable<Vehiculo[]> {
    return this.http.get<Vehiculo[]>(this.endpoint);
  }

  create(payload: VehiculoPayload): Observable<Vehiculo> {
    return this.http.post<Vehiculo>(this.endpoint, payload);
  }

  update(id: number, payload: VehiculoPayload): Observable<Vehiculo> {
    return this.http.put<Vehiculo>(`${this.endpoint}/${id}`, payload);
  }

  delete(id: number): Observable<{ message: string }> {
    return this.http.delete<{ message: string }>(`${this.endpoint}/${id}`);
  }
}
