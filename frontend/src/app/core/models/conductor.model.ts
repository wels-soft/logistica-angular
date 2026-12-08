import { Sucursal } from './sucursal.model';

export interface Conductor {
  id: number;
  nombre_completo: string;
  licencia: string;
  telefono: string;
  sucursal_id: number;
  sucursal?: Sucursal;
  created_at?: string;
  updated_at?: string;
}

export interface ConductorPayload {
  nombre_completo: string;
  licencia: string;
  telefono: string;
  sucursal_id: number;
}
