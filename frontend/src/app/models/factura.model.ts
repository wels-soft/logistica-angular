export interface Empresa {
  id_empresa?: number;
  ruc: string;
  razon_social: string;
  nombre_comercial?: string;
  direccion_matriz: string;
  telefono?: string;
  correo?: string;
  obligado_contabilidad?: string;
  ambiente?: string;
  tipo_emision?: string;
}

export interface DetalleFactura {
  codigo?: string;
  descripcion: string;
  cantidad: number;
  precio_unitario: number;
  descuento: number;
  subtotal: number;
}

export interface Pago {
  forma_pago: string;
  valor: number;
  plazo?: number | string;
  unidad_tiempo?: string;
}

export interface FacturaResumen {
  id_factura: number;
  numero_factura: string;
  fecha_emision: string;
  identificacion: string;
  cliente: string;
  ruc?: string;
  empresa?: string;
  total: number;
  estado: string;
}

export interface FacturaCompleta {
  id_factura: number;
  numero_factura: string;
  fecha_emision: string;
  identificacion: string;
  cliente: string;
  direccion_cliente: string;
  telefono_cliente: string;
  correo_cliente: string;
  ruc: string;
  empresa: string;
  nombre_comercial: string;
  direccion_matriz: string;
  subtotal_0: number;
  subtotal_gravado: number;
  subtotal: number;
  descuento: number;
  iva: number;
  propina: number;
  total: number;
  estado: string;
  detalles: DetalleFactura[];
  pagos: Pago[];
}
