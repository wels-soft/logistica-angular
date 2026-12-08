import { HttpErrorResponse } from '@angular/common/http';
import { Component, OnInit, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { forkJoin } from 'rxjs';
import { Conductor, ConductorPayload } from '../../core/models/conductor.model';
import { Sucursal } from '../../core/models/sucursal.model';
import { ConductoresService } from '../../core/services/conductores.service';
import { SucursalService } from '../../core/services/sucursal.service';
import { extractHttpErrorMessage } from '../../core/utils/http-error.util';
import { FormFieldComponent } from '../../shared/components/form-field/form-field.component';

@Component({
  selector: 'app-conductores',
  standalone: true,
  imports: [ReactiveFormsModule, RouterLink, FormFieldComponent],
  templateUrl: './conductores.component.html',
  styleUrl: './conductores.component.css',
})
export class ConductoresComponent implements OnInit {
  private readonly fb = inject(FormBuilder);
  private readonly conductoresService = inject(ConductoresService);
  private readonly sucursalService = inject(SucursalService);

  protected readonly conductores = signal<Conductor[]>([]);
  protected readonly sucursales = signal<Sucursal[]>([]);
  protected readonly isLoadingList = signal(false);
  protected readonly isSubmitting = signal(false);
  protected readonly deletingId = signal<number | null>(null);
  protected readonly editingId = signal<number | null>(null);
  protected readonly confirmDeleteId = signal<number | null>(null);
  protected readonly errorMessage = signal('');
  protected readonly successMessage = signal('');

  protected readonly conductorForm = this.fb.nonNullable.group({
    nombre_completo: ['', [Validators.required, Validators.minLength(2), Validators.maxLength(150)]],
    licencia: ['', [Validators.required, Validators.minLength(3), Validators.maxLength(60)]],
    telefono: ['', [Validators.required, Validators.pattern(/^[0-9+\-\s()]{7,25}$/)]],
    sucursal_id: [0, [Validators.required, Validators.min(1)]],
  });

  protected readonly telefonoErrors: Record<string, string> = {
    pattern: 'Ingresa un teléfono válido (7 a 25 dígitos o signos + -).',
  };

  ngOnInit(): void {
    this.loadData();
  }

  protected loadData(): void {
    this.isLoadingList.set(true);
    this.errorMessage.set('');

    forkJoin({
      conductores: this.conductoresService.getAll(),
      sucursales: this.sucursalService.getAll(),
    }).subscribe({
      next: ({ conductores, sucursales }) => {
        this.conductores.set(conductores ?? []);
        this.sucursales.set(sucursales ?? []);
        this.isLoadingList.set(false);
      },
      error: (err: HttpErrorResponse) => {
        this.isLoadingList.set(false);
        this.errorMessage.set(
          extractHttpErrorMessage(err, 'No se pudieron cargar los conductores y sucursales.')
        );
      },
    });
  }

  protected onSubmit(): void {
    if (this.conductorForm.invalid || this.isSubmitting()) {
      this.conductorForm.markAllAsTouched();
      return;
    }

    this.isSubmitting.set(true);
    this.errorMessage.set('');
    this.successMessage.set('');

    const raw = this.conductorForm.getRawValue();
    const payload: ConductorPayload = {
      nombre_completo: raw.nombre_completo.trim(),
      licencia: raw.licencia.trim(),
      telefono: raw.telefono.trim(),
      sucursal_id: Number(raw.sucursal_id),
    };

    const currentEditingId = this.editingId();
    if (currentEditingId !== null) {
      this.conductoresService.update(currentEditingId, payload).subscribe({
        next: (updated) => {
          this.conductores.update((items) =>
            items.map((item) => (item.id === updated.id ? updated : item))
          );
          this.resetForm();
          this.isSubmitting.set(false);
          this.successMessage.set(`Conductor "${updated.nombre_completo}" actualizado correctamente.`);
        },
        error: (err: HttpErrorResponse) => {
          this.isSubmitting.set(false);
          this.errorMessage.set(
            extractHttpErrorMessage(err, 'No se pudo actualizar el conductor.')
          );
        },
      });
      return;
    }

    this.conductoresService.create(payload).subscribe({
      next: (created) => {
        this.conductores.update((items) => [...items, created]);
        this.resetForm();
        this.isSubmitting.set(false);
        this.successMessage.set(`Conductor "${created.nombre_completo}" registrado correctamente.`);
      },
      error: (err: HttpErrorResponse) => {
        this.isSubmitting.set(false);
        this.errorMessage.set(extractHttpErrorMessage(err, 'No se pudo crear el conductor.'));
      },
    });
  }

  protected startEdit(conductor: Conductor): void {
    this.confirmDeleteId.set(null);
    this.errorMessage.set('');
    this.successMessage.set('');
    this.editingId.set(conductor.id);
    this.conductorForm.setValue({
      nombre_completo: conductor.nombre_completo,
      licencia: conductor.licencia,
      telefono: conductor.telefono,
      sucursal_id: conductor.sucursal_id,
    });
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

    this.conductoresService.delete(id).subscribe({
      next: () => {
        this.conductores.update((items) => items.filter((item) => item.id !== id));
        if (this.editingId() === id) {
          this.resetForm();
        }
        this.confirmDeleteId.set(null);
        this.deletingId.set(null);
        this.successMessage.set('Conductor eliminado correctamente.');
      },
      error: (err: HttpErrorResponse) => {
        this.deletingId.set(null);
        this.errorMessage.set(extractHttpErrorMessage(err, 'No se pudo eliminar el conductor.'));
      },
    });
  }

  protected get showSucursalError(): boolean {
    const ctrl = this.conductorForm.controls.sucursal_id;
    return ctrl.invalid && (ctrl.dirty || ctrl.touched);
  }

  private resetForm(): void {
    this.editingId.set(null);
    this.conductorForm.reset({
      nombre_completo: '',
      licencia: '',
      telefono: '',
      sucursal_id: 0,
    });
  }
}
