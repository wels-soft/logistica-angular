export interface Sucursal {
  id: number;
  nombre: string;
  ciudad: string;
  direccion: string;
  telefono: string;
  created_at?: string;
  updated_at?: string;
}

export interface SucursalPayload {
  nombre: string;
  ciudad: string;
  direccion: string;
  telefono: string;
}
