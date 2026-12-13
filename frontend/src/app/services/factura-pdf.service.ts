import { Injectable } from '@angular/core';
import { jsPDF } from 'jspdf';
import { Envio } from '../core/models/envio.model';
import { Empresa, FacturaCompleta } from '../models/factura.model';

@Injectable({
  providedIn: 'root',
})
export class FacturaPdfService {
  generarPDFFacturaDesdeEnvio(envio: Envio, valorFlete = 50): void {
    const origen = envio.sucursal
      ? `${envio.sucursal.ciudad} (${envio.sucursal.nombre})`
      : `Sucursal #${envio.sucursal_id}`;
    const destino = envio.ciudad_destino || 'Sin destino';
    const vehiculoInfo = envio.vehiculo
      ? `${envio.vehiculo.placa} - ${envio.vehiculo.marca}`
      : `Vehículo #${envio.vehiculo_id}`;
    const conductorInfo = envio.conductor
      ? `${envio.conductor.nombre_completo} (Lic. ${envio.conductor.licencia})`
      : `Conductor #${envio.conductor_id}`;

    const fechaEmision = this.formatFecha(envio.created_at);
    const subtotal = Number(valorFlete.toFixed(2));
    const iva = Number((subtotal * 0.15).toFixed(2));
    const total = Number((subtotal + iva).toFixed(2));

    const empresa: Empresa = {
      ruc: '1790000000001',
      razon_social: 'WELS SOFT',
      nombre_comercial: 'WELS SOFT',
      direccion_matriz: envio.sucursal
        ? `${envio.sucursal.nombre} - ${envio.sucursal.direccion}, ${envio.sucursal.ciudad}`
        : 'Matriz Principal - Ecuador',
      telefono: envio.sucursal?.telefono || '',
      obligado_contabilidad: 'SI',
      ambiente: 'PRODUCCIÓN',
      tipo_emision: 'NORMAL',
    };

    const factura: FacturaCompleta = {
      id_factura: envio.id,
      numero_factura: envio.codigo_guia,
      fecha_emision: fechaEmision,
      identificacion: '9999999999',
      cliente: envio.cliente_nombre,
      direccion_cliente: destino,
      telefono_cliente: '-',
      correo_cliente: '-',
      ruc: empresa.ruc,
      empresa: empresa.razon_social,
      nombre_comercial: empresa.nombre_comercial || empresa.razon_social,
      direccion_matriz: empresa.direccion_matriz,
      subtotal_0: 0,
      subtotal_gravado: subtotal,
      subtotal,
      descuento: 0,
      iva,
      propina: 0,
      total,
      estado: 'EMITIDA',
      detalles: [
        {
          codigo: envio.codigo_guia,
          descripcion: `Servicio de flete y transporte logística | Ruta: ${origen} -> ${destino} | Vehículo: ${vehiculoInfo} | Conductor: ${conductorInfo}`,
          cantidad: 1,
          precio_unitario: subtotal,
          descuento: 0,
          subtotal,
        },
      ],
      pagos: [
        {
          forma_pago: 'Otros con utilización del sistema financiero',
          valor: total,
          plazo: 0,
          unidad_tiempo: 'días',
        },
      ],
    };

    this.generarPDF(factura, empresa, `Factura-Guia-${envio.codigo_guia}.pdf`);
  }

  generarPDF(f: FacturaCompleta, empresa?: Empresa, fileName?: string): void {
    const doc = new jsPDF({ orientation: 'portrait', unit: 'mm', format: 'a4' });
    const margin = 14;
    const pageWidth = 210;
    const contentWidth = pageWidth - margin * 2; // 182 mm
    let y = 14;

    const razonSocial = empresa?.razon_social || f.empresa || 'WELS SOFT';
    const nombreComercial = empresa?.nombre_comercial || f.nombre_comercial || razonSocial;
    const ruc = empresa?.ruc || f.ruc || '9999999999001';
    const direccionMatriz = empresa?.direccion_matriz || f.direccion_matriz || 'Sin dirección';
    const ambiente = empresa?.ambiente || 'PRUEBAS';
    const tipoEmision = empresa?.tipo_emision || 'NORMAL';

    // 1. Encabezado dividido en 2 cajas
    const boxGap = 6;
    const leftW = 96;
    const rightW = contentWidth - leftW - boxGap;
    const headerH = 44;

    doc.setDrawColor(203, 213, 225);
    doc.setLineWidth(0.35);
    doc.roundedRect(margin, y, leftW, headerH, 2, 2);
    doc.roundedRect(margin + leftW + boxGap, y, rightW, headerH, 2, 2);

    // Caja izquierda: Datos de la empresa
    doc.setTextColor(30, 41, 59);
    doc.setFont('helvetica', 'bold');
    doc.setFontSize(12);
    const nomLines = doc.splitTextToSize(nombreComercial, leftW - 8);
    doc.text(nomLines, margin + 4, y + 8);

    doc.setFont('helvetica', 'normal');
    doc.setFontSize(8.5);
    doc.setTextColor(71, 85, 105);
    let leftY = y + 8 + nomLines.length * 4.5 + 2;
    const razonLines = doc.splitTextToSize(`Razón Social: ${razonSocial}`, leftW - 8);
    doc.text(razonLines, margin + 4, leftY);
    leftY += razonLines.length * 4 + 1;

    const dirLines = doc.splitTextToSize(`Dir. Matriz: ${direccionMatriz}`, leftW - 8);
    doc.text(dirLines, margin + 4, leftY);
    leftY += dirLines.length * 4 + 1;

    if (empresa?.obligado_contabilidad) {
      doc.text(`Obligado a llevar contabilidad: ${empresa.obligado_contabilidad}`, margin + 4, leftY);
    }

    // Caja derecha: FACTURA y metadatos
    const rx = margin + leftW + boxGap + 4;
    doc.setTextColor(30, 41, 59);
    doc.setFont('helvetica', 'bold');
    doc.setFontSize(14);
    doc.text('FACTURA', rx, y + 8);

    doc.setFontSize(8.5);
    const metaRows: [string, string][] = [
      ['RUC:', ruc],
      ['No.:', f.numero_factura],
      ['Emisión:', f.fecha_emision],
      ['Ambiente:', ambiente],
      ['Tipo emisión:', tipoEmision],
      ['Estado:', f.estado || 'EMITIDA'],
    ];

    let ry = y + 14;
    for (const [label, value] of metaRows) {
      doc.setFont('helvetica', 'bold');
      doc.setTextColor(51, 65, 85);
      doc.text(label, rx, ry);
      doc.setFont('helvetica', 'normal');
      doc.setTextColor(15, 23, 42);
      doc.text(String(value ?? ''), rx + 24, ry);
      ry += 5;
    }

    y += headerH + 6;

    // 2. Sección Datos del cliente con celdas sombreadas (#f1f5f9)
    doc.setFillColor(30, 41, 59);
    doc.rect(margin, y, contentWidth, 6.5, 'F');
    doc.setTextColor(255, 255, 255);
    doc.setFont('helvetica', 'bold');
    doc.setFontSize(9);
    doc.text('Datos del cliente', margin + 3, y + 4.5);
    y += 6.5;

    const clientRows: [string, string, string, string][] = [
      ['Cliente:', f.cliente || '', 'Identificación:', f.identificacion || ''],
      ['Dirección:', f.direccion_cliente || '-', 'Teléfono:', f.telefono_cliente || '-'],
      ['Correo:', f.correo_cliente || '-', 'Fecha Emisión:', f.fecha_emision || '-'],
    ];

    const cCol1 = 22;
    const cCol2 = 82;
    const cCol3 = 28;
    const cCol4 = contentWidth - cCol1 - cCol2 - cCol3;

    doc.setFontSize(8.5);
    for (const [l1, v1, l2, v2] of clientRows) {
      doc.setFillColor(241, 245, 249); // #f1f5f9
      doc.setDrawColor(203, 213, 225);
      doc.rect(margin, y, cCol1, 6.5, 'FD');
      doc.rect(margin + cCol1 + cCol2, y, cCol3, 6.5, 'FD');
      doc.rect(margin + cCol1, y, cCol2, 6.5, 'D');
      doc.rect(margin + cCol1 + cCol2 + cCol3, y, cCol4, 6.5, 'D');

      doc.setFont('helvetica', 'bold');
      doc.setTextColor(51, 65, 85);
      doc.text(l1, margin + 2, y + 4.4);
      doc.text(l2, margin + cCol1 + cCol2 + 2, y + 4.4);

      doc.setFont('helvetica', 'normal');
      doc.setTextColor(15, 23, 42);
      doc.text(doc.splitTextToSize(v1, cCol2 - 4)[0] ?? '', margin + cCol1 + 2, y + 4.4);
      doc.text(doc.splitTextToSize(v2, cCol4 - 4)[0] ?? '', margin + cCol1 + cCol2 + cCol3 + 2, y + 4.4);
      y += 6.5;
    }

    y += 6;

    // 3. Tabla Detalle de factura
    doc.setTextColor(30, 41, 59);
    doc.setFont('helvetica', 'bold');
    doc.setFontSize(9.5);
    doc.text('Detalle de factura', margin, y);
    y += 2.5;

    const dCols = [
      { title: 'Código', width: 24, align: 'left' as const },
      { title: 'Descripción', width: 72, align: 'left' as const },
      { title: 'Cant.', width: 16, align: 'right' as const },
      { title: 'P. unitario', width: 24, align: 'right' as const },
      { title: 'Descuento', width: 22, align: 'right' as const },
      { title: 'Subtotal', width: 24, align: 'right' as const },
    ];

    // Cabecera tabla detalle
    doc.setFillColor(30, 41, 59);
    doc.rect(margin, y, contentWidth, 7, 'F');
    doc.setTextColor(255, 255, 255);
    doc.setFont('helvetica', 'bold');
    doc.setFontSize(8.5);

    let dx = margin;
    for (const col of dCols) {
      const tx = col.align === 'right' ? dx + col.width - 2 : dx + 2;
      doc.text(col.title, tx, y + 4.8, { align: col.align });
      dx += col.width;
    }
    y += 7;

    // Filas detalle
    doc.setFont('helvetica', 'normal');
    doc.setFontSize(8.5);
    const detalles = f.detalles ?? [];
    detalles.forEach((item, index) => {
      const codigo = item.codigo || `P${String(index + 1).padStart(3, '0')}`;
      const codigoText = doc.splitTextToSize(codigo, dCols[0].width - 4)[0] ?? codigo;
      const descLines = doc.splitTextToSize(item.descripcion || '', dCols[1].width - 4);
      const rowH = Math.max(6.5, descLines.length * 4 + 2.5);

      if (index % 2 === 1) {
        doc.setFillColor(248, 250, 252);
        doc.rect(margin, y, contentWidth, rowH, 'F');
      }
      doc.setDrawColor(226, 232, 240);
      doc.rect(margin, y, contentWidth, rowH, 'D');

      doc.setTextColor(15, 23, 42);
      let cx = margin;
      doc.text(codigoText, cx + 2, y + 4.5);
      cx += dCols[0].width;

      doc.text(descLines, cx + 2, y + 4.5);
      cx += dCols[1].width;

      doc.text(String(item.cantidad ?? 0), cx + dCols[2].width - 2, y + 4.5, { align: 'right' });
      cx += dCols[2].width;

      doc.text(this.money(item.precio_unitario), cx + dCols[3].width - 2, y + 4.5, { align: 'right' });
      cx += dCols[3].width;

      doc.text(this.money(item.descuento), cx + dCols[4].width - 2, y + 4.5, { align: 'right' });
      cx += dCols[4].width;

      doc.text(this.money(item.subtotal), cx + dCols[5].width - 2, y + 4.5, { align: 'right' });
      y += rowH;
    });

    y += 6;

    // 4. Bloque inferior: Forma de pago (izquierda) y Totales (derecha)
    const totalsW = 72;
    const totalsX = margin + contentWidth - totalsW;
    const payW = contentWidth - totalsW - 8;
    const startLowerY = y;

    // Tabla Forma de pago
    doc.setTextColor(30, 41, 59);
    doc.setFont('helvetica', 'bold');
    doc.setFontSize(9.5);
    doc.text('Forma de pago', margin, y);
    let py = y + 2.5;

    const pCols = [
      { title: 'Forma de pago', width: payW - 44, align: 'left' as const },
      { title: 'Valor', width: 22, align: 'right' as const },
      { title: 'Plazo', width: 22, align: 'right' as const },
    ];

    doc.setFillColor(241, 245, 249);
    doc.setDrawColor(203, 213, 225);
    doc.rect(margin, py, payW, 6.5, 'FD');
    doc.setFontSize(8);
    doc.setTextColor(51, 65, 85);

    let px = margin;
    for (const col of pCols) {
      const tx = col.align === 'right' ? px + col.width - 2 : px + 2;
      doc.text(col.title, tx, py + 4.4, { align: col.align });
      px += col.width;
    }
    py += 6.5;

    doc.setFont('helvetica', 'normal');
    doc.setTextColor(15, 23, 42);
    const pagos = f.pagos?.length
      ? f.pagos
      : [{ forma_pago: 'Efectivo / Otros', valor: f.total, plazo: 0, unidad_tiempo: 'días' }];

    for (const pago of pagos) {
      doc.setDrawColor(226, 232, 240);
      doc.rect(margin, py, payW, 6.5, 'D');
      const plazoText =
        pago.plazo !== undefined && pago.plazo !== null
          ? `${pago.plazo} ${pago.unidad_tiempo ?? 'días'}`.trim()
          : '0 días';
      doc.text(doc.splitTextToSize(pago.forma_pago, pCols[0].width - 4)[0] ?? '', margin + 2, py + 4.4);
      doc.text(this.money(pago.valor), margin + pCols[0].width + pCols[1].width - 2, py + 4.4, { align: 'right' });
      doc.text(plazoText, margin + payW - 2, py + 4.4, { align: 'right' });
      py += 6.5;
    }

    // Bloque de totales alineado a la derecha
    let ty = startLowerY;
    const totalRows: [string, number][] = [
      ['Subtotal IVA %', f.subtotal_gravado],
      ['Subtotal IVA 0%', f.subtotal_0],
      ['Subtotal sin impuestos', f.subtotal],
      ['Descuento', f.descuento],
      ['IVA', f.iva],
      ['Propina', f.propina],
    ];

    doc.setFontSize(8.5);
    for (const [label, amount] of totalRows) {
      doc.setDrawColor(226, 232, 240);
      doc.rect(totalsX, ty, totalsW, 6.2, 'D');
      doc.setFont('helvetica', 'normal');
      doc.setTextColor(51, 65, 85);
      doc.text(label, totalsX + 2.5, ty + 4.3);
      doc.setTextColor(15, 23, 42);
      doc.text(`$${this.money(amount)}`, totalsX + totalsW - 2.5, ty + 4.3, { align: 'right' });
      ty += 6.2;
    }

    // Barra azul #1e293b con VALOR TOTAL
    doc.setFillColor(30, 41, 59); // #1e293b
    doc.rect(totalsX, ty, totalsW, 7.5, 'F');
    doc.setFont('helvetica', 'bold');
    doc.setFontSize(9.5);
    doc.setTextColor(255, 255, 255);
    doc.text('VALOR TOTAL', totalsX + 2.5, ty + 5.1);
    doc.text(`$${this.money(f.total)}`, totalsX + totalsW - 2.5, ty + 5.1, { align: 'right' });

    // Pie de página centrado
    doc.setFont('helvetica', 'normal');
    doc.setFontSize(8);
    doc.setTextColor(100, 116, 139);
    doc.text(
      `Documento generado electrónicamente — ${nombreComercial} | RUC ${ruc}`,
      pageWidth / 2,
      284,
      { align: 'center' }
    );

    doc.save(fileName || `Factura-${f.numero_factura}.pdf`);
  }

  private formatFecha(raw?: string): string {
    if (!raw) {
      return new Date().toISOString().slice(0, 10);
    }
    const parsed = new Date(raw);
    if (Number.isNaN(parsed.getTime())) {
      return raw.slice(0, 10);
    }
    return parsed.toISOString().slice(0, 10);
  }

  private money(value: number | undefined | null): string {
    return Number(value ?? 0).toFixed(2);
  }
}
