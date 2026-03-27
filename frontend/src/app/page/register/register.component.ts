import { Component, signal } from '@angular/core';
import {
  AbstractControl,
  FormControl,
  FormGroup,
  ReactiveFormsModule,
  ValidatorFn,
  Validators,
} from '@angular/forms';
import { passwordMatchValidator } from '../../validators/password-match.validator';
import { AuthService } from '../../services/api/auth.service';
import { Router } from '@angular/router';

@Component({
  selector: 'app-register',
  imports: [ReactiveFormsModule],
  templateUrl: './register.component.html',
  styleUrl: './register.component.css',
})
export class RegisterComponent {
  formData = new FormGroup(
    {
      username: new FormControl('', {
        nonNullable: true,
        validators: [Validators.required],
      }),
      password: new FormControl('', {
        nonNullable: true,
        validators: [Validators.required, Validators.minLength(6)],
      }),
      confirmPassword: new FormControl('', [Validators.required]),
    },
    { validators: passwordMatchValidator },
  );
  isLoading = signal(false);

  constructor(
    private authSerivce: AuthService,
    private router: Router,
  ) {}

  onClickRegister() {
    this.formData.markAllAsTouched();
    if (this.formData.invalid || this.isLoading()) return;

    const username = this.formData.get('username')!.value;
    const password = this.formData.get('password')!.value;

    this.isLoading.set(true);

    this.authSerivce.register(username, password).subscribe({
      next: () => {
        this.isLoading.set(false);
        alert('สมัครสมาชิกสำเร็จ');
        this.router.navigate(['/login']);
      },
      error: (err) => {
        this.isLoading.set(false);
        switch (err.status) {
          case 409:
            alert('ชื่อผู้ใช้นี้มีในระบบแล้ว');
            break;
          case 400:
            alert('ข้อมูลไม่ถูกต้อง กรุณาตรวจสอบอีกครั้ง');
            break;
          default:
            alert('เกิดข้อผิดพลาด กรุณาลองใหม่อีกครั้ง');
        }
      },
    });
  }
}
