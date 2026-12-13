import { HttpErrorResponse } from '@angular/common/http';
import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { forkJoin } from 'rxjs';
import { CIUDADES_ECUADOR } from '../../core/data/ciudades-ecuador';
import { Envio, EnvioPayload, EstadoEnvio } from '../../core/models/envio.model';
import { Vehiculo } from '../../core/models/vehiculo.model';
import { EnviosService } from '../../core/services/envios.service';
import { VehiculosService } from '../../core/services/vehiculos.service';
import { extractHttpErrorMessage } from '../../core/utils/http-error.util';
import { FacturaPdfService } from '../../services/factura-pdf.service';
import { FormFieldComponent } from '../../shared/components/form-field/form-field.component';

type EstadoFiltro = 'Todos' | EstadoEnvio;

@Component({
  selector: 'app-envios',
  standalone: true,
  imports: [ReactiveFormsModule, RouterLink, FormFieldComponent],
  templateUrl: './envios.component.html',
  styleUrl: './envios.component.css',
})
export class EnviosComponent implements OnInit {
  private readonly fb = inject(FormBuilder);
  private readonly enviosService = inject(EnviosService);
  private readonly vehiculosService = inject(VehiculosService);
  private readonly facturaPdfService = inject(FacturaPdfService);

  protected readonly ciudadesEcuador = CIUDADES_ECUADOR;
  protected readonly estadosDisponibles: EstadoEnvio[] = ['Pendiente', 'En Ruta', 'Entregado'];
  protected readonly filtrosEstado: EstadoFiltro[] = ['Todos', 'Pendiente', 'En Ruta', 'Entregado'];

  protected readonly envios = signal<Envio[]>([]);
  protected readonly vehiculos = signal<Vehiculo[]>([]);
  protected readonly selectedVehiculoId = signal<number>(0);
  protected readonly searchQuery = signal('');
  protected readonly estadoFilter = signal<EstadoFiltro>('Todos');

  protected readonly isLoadingList = signal(false);
  protected readonly isSubmitting = signal(false);
  protected readonly updatingStatusId = signal<number | null>(null);
  protected readonly deletingId = signal<number | null>(null);
  protected readonly editingId = signal<number | null>(null);
  protected readonly confirmDeleteId = signal<number | null>(null);
  protected readonly errorMessage = signal('');
  protected readonly successMessage = signal('');

  protected readonly envioForm = this.fb.nonNullable.group({
    codigo_guia: ['', [Validators.required, Validators.minLength(3), Validators.maxLength(60)]],
    cliente_nombre: ['', [Validators.required, Validators.minLength(2), Validators.maxLength(150)]],
    ciudad_destino: ['', [Validators.required, Validators.minLength(2), Validators.maxLength(100)]],
    estado: ['Pendiente' as EstadoEnvio, [Validators.required]],
    vehiculo_id: [0, [Validators.required, Validators.min(1)]],
    conductor_id: [0, [Validators.required, Validators.min(1)]],
    sucursal_id: [0, [Validators.required, Validators.min(1)]],
  });

  // KPIs reactivos calculados en vivo
  protected readonly totalGuias = computed(() => this.envios().length);
  protected readonly enRutaCount = computed(
    () => this.envios().filter((e) => e.estado === 'En Ruta').length
  );
  protected readonly entregadosCount = computed(
    () => this.envios().filter((e) => e.estado === 'Entregado').length
  );

  // Vehículo seleccionado para autocompletar conductor y sucursal
  protected readonly selectedVehiculo = computed(
    () => this.vehiculos().find((v) => v.id === this.selectedVehiculoId()) ?? null
  );

  protected readonly autoConductorDisplay = computed(() => {
    const vehiculo = this.selectedVehiculo();
    if (!vehiculo) {
      return '';
    }
    if (vehiculo.conductor) {
      return `${vehiculo.conductor.nombre_completo} (Lic. ${vehiculo.conductor.licencia})`;
    }
    return `Conductor #${vehiculo.conductor_id}`;
  });

  protected readonly autoSucursalDisplay = computed(() => {
    const vehiculo = this.selectedVehiculo();
    if (!vehiculo) {
      return '';
    }
    if (vehiculo.sucursal) {
      return `${vehiculo.sucursal.nombre} (${vehiculo.sucursal.ciudad})`;
    }
    return `Sucursal #${vehiculo.sucursal_id}`;
  });

  // Filtro instantáneo en tiempo real sin recargar la página
  protected readonly filteredEnvios = computed(() => {
    const query = this.searchQuery().trim().toLowerCase();
    const estado = this.estadoFilter();

    return this.envios().filter((item) => {
      if (estado !== 'Todos' && item.estado !== estado) {
        return false;
      }
      if (!query) {
        return true;
      }
      return (
        item.codigo_guia.toLowerCase().includes(query) ||
        item.cliente_nombre.toLowerCase().includes(query) ||
        item.ciudad_destino.toLowerCase().includes(query)
      );
    });
  });

  constructor() {
    this.envioForm.controls.vehiculo_id.valueChanges
      .pipe(takeUntilDestroyed())
      .subscribe((vehiculoId) => {
        const numericId = Number(vehiculoId) || 0;
        this.applyVehiculoCascade(numericId);
      });
  }

  ngOnInit(): void {
    this.loadData();
  }

  protected loadData(): void {
    this.isLoadingList.set(true);
    this.errorMessage.set('');

    forkJoin({
      envios: this.enviosService.getAll(),
      vehiculos: this.vehiculosService.getAll(),
    }).subscribe({
      next: ({ envios, vehiculos }) => {
        const list = envios ?? [];
        this.envios.set(list);
        this.vehiculos.set(vehiculos ?? []);
        if (this.editingId() === null && !this.envioForm.controls.codigo_guia.dirty) {
          this.envioForm.controls.codigo_guia.setValue(this.computeNextCodigoGuia(list), {
            emitEvent: false,
          });
        }
        this.isLoadingList.set(false);
      },
      error: (err: HttpErrorResponse) => {
        this.isLoadingList.set(false);
        this.errorMessage.set(
          extractHttpErrorMessage(err, 'No se pudieron cargar los envíos y vehículos.')
        );
      },
    });
  }

  protected onSearchInput(value: string): void {
    this.searchQuery.set(value);
  }

  protected setEstadoFilter(estado: EstadoFiltro): void {
    this.estadoFilter.set(estado);
  }

  protected onSubmit(): void {
    if (this.envioForm.invalid || this.isSubmitting()) {
      this.envioForm.markAllAsTouched();
      return;
    }

    this.isSubmitting.set(true);
    this.errorMessage.set('');
    this.successMessage.set('');

    const raw = this.envioForm.getRawValue();
    const payload: EnvioPayload = {
      codigo_guia: raw.codigo_guia.trim().toUpperCase(),
      cliente_nombre: raw.cliente_nombre.trim(),
      ciudad_destino: raw.ciudad_destino.trim(),
      estado: raw.estado,
      vehiculo_id: Number(raw.vehiculo_id),
      conductor_id: Number(raw.conductor_id),
      sucursal_id: Number(raw.sucursal_id),
    };

    const currentEditingId = this.editingId();
    if (currentEditingId !== null) {
      this.enviosService.update(currentEditingId, payload).subscribe({
        next: (updated) => {
          this.envios.update((items) =>
            items.map((item) => (item.id === updated.id ? updated : item))
          );
          this.resetForm();
          this.isSubmitting.set(false);
          this.successMessage.set(`Guía "${updated.codigo_guia}" actualizada correctamente.`);
        },
        error: (err: HttpErrorResponse) => {
          this.isSubmitting.set(false);
          this.errorMessage.set(extractHttpErrorMessage(err, 'No se pudo actualizar el envío.'));
        },
      });
      return;
    }

    this.enviosService.create(payload).subscribe({
      next: (created) => {
        this.envios.update((items) => [...items, created]);
        this.resetForm();
        this.isSubmitting.set(false);
        this.successMessage.set(`Guía "${created.codigo_guia}" registrada correctamente.`);
      },
      error: (err: HttpErrorResponse) => {
        this.isSubmitting.set(false);
        this.errorMessage.set(extractHttpErrorMessage(err, 'No se pudo crear el envío.'));
      },
    });
  }

  protected getNextEstado(estado: EstadoEnvio): EstadoEnvio | null {
    if (estado === 'Pendiente') {
      return 'En Ruta';
    }
    if (estado === 'En Ruta') {
      return 'Entregado';
    }
    return null;
  }

  protected advanceEstado(envio: Envio): void {
    const nextEstado = this.getNextEstado(envio.estado);
    if (!nextEstado || this.updatingStatusId() !== null) {
      return;
    }

    this.updatingStatusId.set(envio.id);
    this.errorMessage.set('');
    this.successMessage.set('');

    const payload: EnvioPayload = {
      codigo_guia: envio.codigo_guia,
      cliente_nombre: envio.cliente_nombre,
      ciudad_destino: envio.ciudad_destino,
      estado: nextEstado,
      vehiculo_id: envio.vehiculo_id,
      conductor_id: envio.conductor_id,
      sucursal_id: envio.sucursal_id,
    };

    this.enviosService.update(envio.id, payload).subscribe({
      next: (updated) => {
        this.envios.update((items) =>
          items.map((item) => (item.id === updated.id ? updated : item))
        );
        if (this.editingId() === updated.id) {
          this.envioForm.controls.estado.setValue(updated.estado);
        }
        this.updatingStatusId.set(null);
        this.successMessage.set(
          `Guía "${updated.codigo_guia}" actualizada a estado "${updated.estado}".`
        );
      },
      error: (err: HttpErrorResponse) => {
        this.updatingStatusId.set(null);
        this.errorMessage.set(
          extractHttpErrorMessage(err, 'No se pudo avanzar el estado del envío.')
        );
      },
    });
  }

  protected descargarFacturaPdf(envio: Envio): void {
    this.facturaPdfService.generarPDFFacturaDesdeEnvio(envio);
  }

  protected startEdit(envio: Envio): void {
    this.confirmDeleteId.set(null);
    this.errorMessage.set('');
    this.successMessage.set('');
    this.editingId.set(envio.id);
    this.selectedVehiculoId.set(envio.vehiculo_id);
    this.envioForm.setValue(
      {
        codigo_guia: envio.codigo_guia,
        cliente_nombre: envio.cliente_nombre,
        ciudad_destino: envio.ciudad_destino,
        estado: envio.estado,
        vehiculo_id: envio.vehiculo_id,
        conductor_id: envio.conductor_id,
        sucursal_id: envio.sucursal_id,
      },
      { emitEvent: false }
    );
  }

  protected cancelEdit(): void {
    this.resetForm();
    this.errorMessage.set('');
  }

  protected requestDelete(id: number): void {
    this.confirmDeleteId.set(id);
  }

  protected cancelDelete(): void {
    this.confirmDeleteId.set(null);
  }

  protected confirmDelete(id: number): void {
    if (this.deletingId() !== null) {
      return;
    }

    this.deletingId.set(id);
    this.errorMessage.set('');
    this.successMessage.set('');

    this.enviosService.delete(id).subscribe({
      next: () => {
        this.envios.update((items) => items.filter((item) => item.id !== id));
        if (this.editingId() === id) {
          this.resetForm();
        }
        this.confirmDeleteId.set(null);
        this.deletingId.set(null);
        this.successMessage.set('Envío eliminado correctamente.');
      },
      error: (err: HttpErrorResponse) => {
        this.deletingId.set(null);
        this.errorMessage.set(extractHttpErrorMessage(err, 'No se pudo eliminar el envío.'));
      },
    });
  }

  protected get showVehiculoError(): boolean {
    const ctrl = this.envioForm.controls.vehiculo_id;
    return ctrl.invalid && (ctrl.dirty || ctrl.touched);
  }

  private applyVehiculoCascade(vehiculoId: number): void {
    this.selectedVehiculoId.set(vehiculoId);
    const vehiculo = this.vehiculos().find((v) => v.id === vehiculoId);
    if (vehiculo) {
      this.envioForm.patchValue(
        {
          conductor_id: vehiculo.conductor_id,
          sucursal_id: vehiculo.sucursal_id,
        },
        { emitEvent: false }
      );
      return;
    }

    this.envioForm.patchValue(
      {
        conductor_id: 0,
        sucursal_id: 0,
      },
      { emitEvent: false }
    );
  }

  private computeNextCodigoGuia(envios: Envio[]): string {
    let maxNum = 0;
    let detectedPrefix = 'GUIA-';
    const existing = new Set<string>();

    for (const item of envios) {
      const trimmed = (item.codigo_guia || '').trim().toUpperCase();
      if (!trimmed) {
        continue;
      }
      existing.add(trimmed);
      const match = /^(.*?)(\d+)$/.exec(trimmed);
      if (match) {
        const n = Number(match[2]);
        if (!Number.isNaN(n) && n > maxNum) {
          maxNum = n;
          if (match[1]) {
            detectedPrefix = match[1];
          }
        }
      }
    }

    let next = maxNum + 1;
    while (true) {
      const candidate = `${detectedPrefix}${String(next).padStart(4, '0')}`;
      if (!existing.has(candidate)) {
        return candidate;
      }
      next++;
    }
  }

  private resetForm(): void {
    this.editingId.set(null);
    this.selectedVehiculoId.set(0);
    this.envioForm.reset(
      {
        codigo_guia: this.computeNextCodigoGuia(this.envios()),
        cliente_nombre: '',
        ciudad_destino: '',
        estado: 'Pendiente',
        vehiculo_id: 0,
        conductor_id: 0,
        sucursal_id: 0,
      },
      { emitEvent: false }
    );
  }
}
