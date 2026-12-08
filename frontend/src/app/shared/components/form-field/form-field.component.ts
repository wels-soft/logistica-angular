import { Component, Input } from '@angular/core';
import { FormControl, ReactiveFormsModule } from '@angular/forms';

@Component({
  selector: 'app-form-field',
  standalone: true,
  imports: [ReactiveFormsModule],
  templateUrl: './form-field.component.html',
  styleUrl: './form-field.component.css',
})
export class FormFieldComponent {
  @Input({ required: true }) id!: string;
  @Input({ required: true }) label!: string;
  @Input({ required: true }) control!: FormControl<string>;
  @Input() type: 'text' | 'password' | 'tel' | 'email' = 'text';
  @Input() placeholder = '';
  @Input() autocomplete = 'off';
  @Input() list: string | null = null;
  @Input() requiredField = true;
  @Input() customErrors: Record<string, string> = {};

  get showError(): boolean {
    return this.control.invalid && (this.control.dirty || this.control.touched);
  }

  get errorId(): string {
    return `${this.id}-error`;
  }

  get errorMessage(): string {
    const errors = this.control.errors;
    if (!errors) {
      return '';
    }

    for (const key of Object.keys(errors)) {
      if (this.customErrors[key]) {
        return this.customErrors[key];
      }
    }

    if (errors['required']) {
      return `El campo ${this.label.toLowerCase()} es obligatorio.`;
    }
    if (errors['minlength']) {
      const reqLen = errors['minlength']?.['requiredLength'];
      return `Debe tener al menos ${reqLen} caracteres.`;
    }
    if (errors['maxlength']) {
      const reqLen = errors['maxlength']?.['requiredLength'];
      return `No debe exceder ${reqLen} caracteres.`;
    }
    if (errors['pattern']) {
      return `El formato de ${this.label.toLowerCase()} no es válido.`;
    }
    return 'Valor inválido.';
  }
}
