import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import { Conductor, ConductorPayload } from '../models/conductor.model';

@Injectable({
  providedIn: 'root',
})
export class ConductoresService {
  private readonly http = inject(HttpClient);
  private readonly endpoint = `${environment.apiUrl}/conductores`;

  getAll(): Observable<Conductor[]> {
    return this.http.get<Conductor[]>(this.endpoint);
  }

  create(payload: ConductorPayload): Observable<Conductor> {
    return this.http.post<Conductor>(this.endpoint, payload);
  }

  update(id: number, payload: ConductorPayload): Observable<Conductor> {
    return this.http.put<Conductor>(`${this.endpoint}/${id}`, payload);
  }

  delete(id: number): Observable<{ message: string }> {
    return this.http.delete<{ message: string }>(`${this.endpoint}/${id}`);
  }
}
