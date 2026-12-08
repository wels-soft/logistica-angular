import { HttpErrorResponse } from '@angular/common/http';
import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { forkJoin } from 'rxjs';
import { Conductor } from '../../core/models/conductor.model';
import { Sucursal } from '../../core/models/sucursal.model';
import { Vehiculo, VehiculoPayload } from '../../core/models/vehiculo.model';
import { ConductoresService } from '../../core/services/conductores.service';
import { SucursalService } from '../../core/services/sucursal.service';
import { VehiculosService } from '../../core/services/vehiculos.service';
import { extractHttpErrorMessage } from '../../core/utils/http-error.util';
import { FormFieldComponent } from '../../shared/components/form-field/form-field.component';

interface VehiculoCatalogoItem {
  marca: string;
  capacidad: string;
}

const CATALOGO_VEHICULOS: VehiculoCatalogoItem[] = [
  {
    marca: 'HINO GH (Camión sencillo)',
    capacidad: '4 a 11 t (Camión sencillo)',
  },
  {
    marca: 'Chevrolet NHR / NPR (Furgón ligero)',
    capacidad: '1.5 a 3.5 t (Furgón)',
  },
  {
    marca: 'Kenworth T800 (Tractomula)',
    capacidad: '28 a 34 t (Tractomula / Mula)',
  },
  {
    marca: 'Mercedes-Benz Actros (Tractocamión)',
    capacidad: '28 a 34 t (Tractocamión)',
  },
  {
    marca: 'Volvo FH16 (Plataforma pesada)',
    capacidad: '35 a 45 t (Plataforma)',
  },
];

@Component({
  selector: 'app-vehiculos',
  standalone: true,
  imports: [ReactiveFormsModule, RouterLink, FormFieldComponent],
  templateUrl: './vehiculos.component.html',
  styleUrl: './vehiculos.component.css',
})
export class VehiculosComponent implements OnInit {
  private readonly fb = inject(FormBuilder);
  private readonly vehiculosService = inject(VehiculosService);
  private readonly sucursalService = inject(SucursalService);
  private readonly conductoresService = inject(ConductoresService);

  protected readonly catalogoVehiculos = CATALOGO_VEHICULOS;
  protected readonly vehiculos = signal<Vehiculo[]>([]);
  protected readonly sucursales = signal<Sucursal[]>([]);
  protected readonly conductores = signal<Conductor[]>([]);
  protected readonly filterBySucursal = signal(true);
  protected readonly selectedSucursalId = signal<number>(0);
  protected readonly marcaPersonalizada = signal<string | null>(null);

  protected readonly isLoadingList = signal(false);
  protected readonly isSubmitting = signal(false);
  protected readonly deletingId = signal<number | null>(null);
  protected readonly editingId = signal<number | null>(null);
  protected readonly confirmDeleteId = signal<number | null>(null);
  protected readonly errorMessage = signal('');
  protected readonly successMessage = signal('');

  protected readonly vehiculoForm = this.fb.nonNullable.group({
    placa: ['', [Validators.required, Validators.minLength(3), Validators.maxLength(20)]],
    marca: ['', [Validators.required, Validators.minLength(2), Validators.maxLength(100)]],
    capacidad: ['', [Validators.required, Validators.minLength(2), Validators.maxLength(100)]],
    sucursal_id: [0, [Validators.required, Validators.min(1)]],
    conductor_id: [0, [Validators.required, Validators.min(1)]],
  });

  protected readonly conductoresDisponibles = computed(() => {
    const all = this.conductores();
    const sucursalId = this.selectedSucursalId();
    if (!this.filterBySucursal() || sucursalId <= 0) {
      return all;
    }
    return all.filter((c) => c.sucursal_id === sucursalId);
  });

  constructor() {
    this.vehiculoForm.controls.marca.valueChanges
      .pipe(takeUntilDestroyed())
      .subscribe((marca) => {
        const match = this.catalogoVehiculos.find((item) => item.marca === marca);
        if (match) {
          this.vehiculoForm.controls.capacidad.setValue(match.capacidad, { emitEvent: false });
        }
      });

    this.vehiculoForm.controls.sucursal_id.valueChanges
      .pipe(takeUntilDestroyed())
      .subscribe((sucursalId) => {
        const numericSucursalId = Number(sucursalId) || 0;
        this.selectedSucursalId.set(numericSucursalId);

        if (this.filterBySucursal() && numericSucursalId > 0) {
          const currentConductorId = Number(this.vehiculoForm.controls.conductor_id.value) || 0;
          if (currentConductorId > 0) {
            const conductorStillValid = this.conductores().some(
              (c) => c.id === currentConductorId && c.sucursal_id === numericSucursalId
            );
            if (!conductorStillValid) {
              this.vehiculoForm.controls.conductor_id.setValue(0, { emitEvent: false });
            }
          }
        }
      });
  }

  ngOnInit(): void {
    this.loadData();
  }

  protected loadData(): void {
    this.isLoadingList.set(true);
    this.errorMessage.set('');

    forkJoin({
      vehiculos: this.vehiculosService.getAll(),
      sucursales: this.sucursalService.getAll(),
      conductores: this.conductoresService.getAll(),
    }).subscribe({
      next: ({ vehiculos, sucursales, conductores }) => {
        this.vehiculos.set(vehiculos ?? []);
        this.sucursales.set(sucursales ?? []);
        this.conductores.set(conductores ?? []);
        this.isLoadingList.set(false);
      },
      error: (err: HttpErrorResponse) => {
        this.isLoadingList.set(false);
        this.errorMessage.set(
          extractHttpErrorMessage(err, 'No se pudieron cargar los vehículos, sucursales y conductores.')
        );
      },
    });
  }

  protected toggleFilterBySucursal(checked: boolean): void {
    this.filterBySucursal.set(checked);
    if (checked && this.selectedSucursalId() > 0) {
      const currentConductorId = Number(this.vehiculoForm.controls.conductor_id.value) || 0;
      const stillValid = this.conductores().some(
        (c) => c.id === currentConductorId && c.sucursal_id === this.selectedSucursalId()
      );
      if (!stillValid) {
        this.vehiculoForm.controls.conductor_id.setValue(0, { emitEvent: false });
      }
    }
  }

  protected onSubmit(): void {
    if (this.vehiculoForm.invalid || this.isSubmitting()) {
      this.vehiculoForm.markAllAsTouched();
      return;
    }

    this.isSubmitting.set(true);
    this.errorMessage.set('');
    this.successMessage.set('');

    const raw = this.vehiculoForm.getRawValue();
    const payload: VehiculoPayload = {
      placa: raw.placa.trim().toUpperCase(),
      marca: raw.marca.trim(),
      capacidad: raw.capacidad.trim(),
      sucursal_id: Number(raw.sucursal_id),
      conductor_id: Number(raw.conductor_id),
    };

    const currentEditingId = this.editingId();
    if (currentEditingId !== null) {
      this.vehiculosService.update(currentEditingId, payload).subscribe({
        next: (updated) => {
          this.vehiculos.update((items) =>
            items.map((item) => (item.id === updated.id ? updated : item))
          );
          this.resetForm();
          this.isSubmitting.set(false);
          this.successMessage.set(`Vehículo "${updated.placa}" actualizado correctamente.`);
        },
        error: (err: HttpErrorResponse) => {
          this.isSubmitting.set(false);
          this.errorMessage.set(extractHttpErrorMessage(err, 'No se pudo actualizar el vehículo.'));
        },
      });
      return;
    }

    this.vehiculosService.create(payload).subscribe({
      next: (created) => {
        this.vehiculos.update((items) => [...items, created]);
        this.resetForm();
        this.isSubmitting.set(false);
        this.successMessage.set(`Vehículo "${created.placa}" registrado correctamente.`);
      },
      error: (err: HttpErrorResponse) => {
        this.isSubmitting.set(false);
        this.errorMessage.set(extractHttpErrorMessage(err, 'No se pudo crear el vehículo.'));
      },
    });
  }

  protected startEdit(vehiculo: Vehiculo): void {
    this.confirmDeleteId.set(null);
    this.errorMessage.set('');
    this.successMessage.set('');
    this.editingId.set(vehiculo.id);

    const assignedDriver = this.conductores().find((c) => c.id === vehiculo.conductor_id);
    if (assignedDriver && assignedDriver.sucursal_id !== vehiculo.sucursal_id) {
      this.filterBySucursal.set(false);
    }

    this.selectedSucursalId.set(vehiculo.sucursal_id);
    const inCatalogo = this.catalogoVehiculos.some((item) => item.marca === vehiculo.marca);
    this.marcaPersonalizada.set(inCatalogo ? null : vehiculo.marca);

    this.vehiculoForm.setValue(
      {
        placa: vehiculo.placa,
        marca: vehiculo.marca,
        capacidad: vehiculo.capacidad,
        sucursal_id: vehiculo.sucursal_id,
        conductor_id: vehiculo.conductor_id,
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

    this.vehiculosService.delete(id).subscribe({
      next: () => {
        this.vehiculos.update((items) => items.filter((item) => item.id !== id));
        if (this.editingId() === id) {
          this.resetForm();
        }
        this.confirmDeleteId.set(null);
        this.deletingId.set(null);
        this.successMessage.set('Vehículo eliminado correctamente.');
      },
      error: (err: HttpErrorResponse) => {
        this.deletingId.set(null);
        this.errorMessage.set(extractHttpErrorMessage(err, 'No se pudo eliminar el vehículo.'));
      },
    });
  }

  protected get showMarcaError(): boolean {
    const ctrl = this.vehiculoForm.controls.marca;
    return ctrl.invalid && (ctrl.dirty || ctrl.touched);
  }

  protected get showSucursalError(): boolean {
    const ctrl = this.vehiculoForm.controls.sucursal_id;
    return ctrl.invalid && (ctrl.dirty || ctrl.touched);
  }

  protected get showConductorError(): boolean {
    const ctrl = this.vehiculoForm.controls.conductor_id;
    return ctrl.invalid && (ctrl.dirty || ctrl.touched);
  }

  private resetForm(): void {
    this.editingId.set(null);
    this.selectedSucursalId.set(0);
    this.marcaPersonalizada.set(null);
    this.vehiculoForm.reset(
      {
        placa: '',
        marca: '',
        capacidad: '',
        sucursal_id: 0,
        conductor_id: 0,
      },
      { emitEvent: false }
    );
  }
}
