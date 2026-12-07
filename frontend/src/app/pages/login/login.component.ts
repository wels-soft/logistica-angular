import { HttpErrorResponse } from '@angular/common/http';
import { Component, OnInit, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { ActivatedRoute, Router } from '@angular/router';
import { AuthService } from '../../core/services/auth.service';
import { FormFieldComponent } from '../../shared/components/form-field/form-field.component';

@Component({
  selector: 'app-login',
  standalone: true,
  imports: [ReactiveFormsModule, FormFieldComponent],
  templateUrl: './login.component.html',
  styleUrl: './login.component.css',
})
export class LoginComponent implements OnInit {
  private readonly fb = inject(FormBuilder);
  private readonly authService = inject(AuthService);
  private readonly router = inject(Router);
  private readonly route = inject(ActivatedRoute);

  protected readonly isLoading = signal(false);
  protected readonly errorMessage = signal('');

  protected readonly loginForm = this.fb.nonNullable.group({
    usuario: ['', [Validators.required, Validators.minLength(3), Validators.maxLength(100)]],
    password: ['', [Validators.required, Validators.minLength(6), Validators.maxLength(100)]],
  });

  ngOnInit(): void {
    const expired = this.route.snapshot.queryParamMap.get('expired');
    if (expired === '1') {
      this.errorMessage.set('Tu sesión ha expirado. Inicia sesión nuevamente.');
    }
  }

  protected onSubmit(): void {
    if (this.loginForm.invalid || this.isLoading()) {
      this.loginForm.markAllAsTouched();
      return;
    }

    this.isLoading.set(true);
    this.errorMessage.set('');

    const { usuario, password } = this.loginForm.getRawValue();
    this.authService.login({ usuario: usuario.trim(), password }).subscribe({
      next: () => {
        this.isLoading.set(false);
        void this.router.navigate(['/sucursales']);
      },
      error: (err: HttpErrorResponse) => {
        this.isLoading.set(false);
        if (err.status === 401) {
          this.errorMessage.set('Credenciales inválidas. Verifica tu usuario y contraseña.');
        } else if (err.status === 0) {
          this.errorMessage.set('No fue posible conectar con el servidor. Intenta nuevamente.');
        } else {
          this.errorMessage.set(err.error?.['error'] ?? 'Ocurrió un error al iniciar sesión.');
        }
      },
    });
  }
}
