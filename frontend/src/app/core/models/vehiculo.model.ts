import { Conductor } from './conductor.model';
import { Sucursal } from './sucursal.model';

export interface Vehiculo {
  id: number;
  placa: string;
  marca: string;
  capacidad: string;
  sucursal_id: number;
  sucursal?: Sucursal;
  conductor_id: number;
  conductor?: Conductor;
  created_at?: string;
  updated_at?: string;
}

export interface VehiculoPayload {
  placa: string;
  marca: string;
  capacidad: string;
  sucursal_id: number;
  conductor_id: number;
}
