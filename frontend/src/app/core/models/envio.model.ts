import { Conductor } from './conductor.model';
import { Sucursal } from './sucursal.model';
import { Vehiculo } from './vehiculo.model';

export type EstadoEnvio = 'Pendiente' | 'En Ruta' | 'Entregado';

export interface Envio {
  id: number;
  codigo_guia: string;
  cliente_nombre: string;
  ciudad_destino: string;
  estado: EstadoEnvio;
  vehiculo_id: number;
  vehiculo?: Vehiculo;
  conductor_id: number;
  conductor?: Conductor;
  sucursal_id: number;
  sucursal?: Sucursal;
  created_at?: string;
  updated_at?: string;
}

export interface EnvioPayload {
  codigo_guia: string;
  cliente_nombre: string;
  ciudad_destino: string;
  estado: EstadoEnvio;
  vehiculo_id: number;
  conductor_id: number;
  sucursal_id: number;
}
