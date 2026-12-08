import { HttpErrorResponse } from '@angular/common/http';
import { Component, OnInit, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { CIUDADES_ECUADOR } from '../../core/data/ciudades-ecuador';
import { Sucursal, SucursalPayload } from '../../core/models/sucursal.model';
import { SucursalService } from '../../core/services/sucursal.service';
import { FormFieldComponent } from '../../shared/components/form-field/form-field.component';

@Component({
  selector: 'app-sucursales',
  standalone: true,
  imports: [ReactiveFormsModule, FormFieldComponent],
  templateUrl: './sucursales.component.html',
  styleUrl: './sucursales.component.css',
})
export class SucursalesComponent implements OnInit {
  private readonly fb = inject(FormBuilder);
  private readonly sucursalService = inject(SucursalService);

  protected readonly ciudadesEcuador = CIUDADES_ECUADOR;
  protected readonly sucursales = signal<Sucursal[]>([]);
  protected readonly isLoadingList = signal(false);
  protected readonly isSubmitting = signal(false);
  protected readonly deletingId = signal<number | null>(null);
  protected readonly editingId = signal<number | null>(null);
  protected readonly confirmDeleteId = signal<number | null>(null);
  protected readonly errorMessage = signal('');
  protected readonly successMessage = signal('');

  protected readonly sucursalForm = this.fb.nonNullable.group({
    nombre: ['', [Validators.required, Validators.minLength(2), Validators.maxLength(150)]],
    ciudad: ['', [Validators.required, Validators.minLength(2), Validators.maxLength(100)]],
    direccion: ['', [Validators.required, Validators.minLength(4), Validators.maxLength(255)]],
    telefono: ['', [Validators.required, Validators.pattern(/^[0-9+\-\s()]{7,25}$/)]],
  });

  protected readonly telefonoErrors: Record<string, string> = {
    pattern: 'Ingresa un teléfono válido (7 a 25 dígitos o signos + -).',
  };

  ngOnInit(): void {
    this.loadSucursales();
  }

  protected loadSucursales(): void {
    this.isLoadingList.set(true);
    this.errorMessage.set('');

    this.sucursalService.getAll().subscribe({
      next: (data) => {
        this.sucursales.set(data ?? []);
        this.isLoadingList.set(false);
      },
      error: (err: HttpErrorResponse) => {
        this.isLoadingList.set(false);
        this.errorMessage.set(this.extractErrorMessage(err, 'No se pudieron cargar las sucursales.'));
      },
    });
  }

  protected onSubmit(): void {
    if (this.sucursalForm.invalid || this.isSubmitting()) {
      this.sucursalForm.markAllAsTouched();
      return;
    }

    this.isSubmitting.set(true);
    this.errorMessage.set('');
    this.successMessage.set('');

    const raw = this.sucursalForm.getRawValue();
    const payload: SucursalPayload = {
      nombre: raw.nombre.trim(),
      ciudad: raw.ciudad.trim(),
      direccion: raw.direccion.trim(),
      telefono: raw.telefono.trim(),
    };

    const currentEditingId = this.editingId();
    if (currentEditingId !== null) {
      this.sucursalService.update(currentEditingId, payload).subscribe({
        next: (updated) => {
          this.sucursales.update((items) =>
            items.map((item) => (item.id === updated.id ? updated : item))
          );
          this.resetForm();
          this.isSubmitting.set(false);
          this.successMessage.set(`Sucursal "${updated.nombre}" actualizada correctamente.`);
        },
        error: (err: HttpErrorResponse) => {
          this.isSubmitting.set(false);
          this.errorMessage.set(this.extractErrorMessage(err, 'No se pudo actualizar la sucursal.'));
        },
      });
      return;
    }

    this.sucursalService.create(payload).subscribe({
      next: (created) => {
        this.sucursales.update((items) => [...items, created]);
        this.resetForm();
        this.isSubmitting.set(false);
        this.successMessage.set(`Sucursal "${created.nombre}" creada correctamente.`);
      },
      error: (err: HttpErrorResponse) => {
        this.isSubmitting.set(false);
        this.errorMessage.set(this.extractErrorMessage(err, 'No se pudo crear la sucursal.'));
      },
    });
  }

  protected startEdit(sucursal: Sucursal): void {
    this.confirmDeleteId.set(null);
    this.errorMessage.set('');
    this.successMessage.set('');
    this.editingId.set(sucursal.id);
    this.sucursalForm.setValue({
      nombre: sucursal.nombre,
      ciudad: sucursal.ciudad,
      direccion: sucursal.direccion,
      telefono: sucursal.telefono,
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

    this.sucursalService.delete(id).subscribe({
      next: () => {
        this.sucursales.update((items) => items.filter((item) => item.id !== id));
        if (this.editingId() === id) {
          this.resetForm();
        }
        this.confirmDeleteId.set(null);
        this.deletingId.set(null);
        this.successMessage.set('Sucursal eliminada correctamente.');
      },
      error: (err: HttpErrorResponse) => {
        this.deletingId.set(null);
        this.errorMessage.set(this.extractErrorMessage(err, 'No se pudo eliminar la sucursal.'));
      },
    });
  }

  private resetForm(): void {
    this.editingId.set(null);
    this.sucursalForm.reset({
      nombre: '',
      ciudad: '',
      direccion: '',
      telefono: '',
    });
  }

  private extractErrorMessage(err: HttpErrorResponse, fallback: string): string {
    if (err.status === 403) {
      return 'Token de seguridad XSRF inválido o expirado. Recarga e intenta de nuevo.';
    }
    if (err.status === 0) {
      return 'Error de conexión con el servidor.';
    }
    return err.error?.['error'] ?? fallback;
  }
}
