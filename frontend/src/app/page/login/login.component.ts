import { Component, signal } from '@angular/core';
import { Router, RouterLink } from '@angular/router';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { AuthService } from '../../services/api/auth.service';

@Component({
  selector: 'app-login',
  imports: [RouterLink, ReactiveFormsModule],
  templateUrl: './login.component.html',
  styleUrl: './login.component.css',
})
export class LoginComponent {
  formData = new FormGroup({
    username: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required],
    }),
    password: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required],
    }),
  });

  isLoading = signal(false);

  constructor(
    private authService: AuthService,
    private router: Router,
  ) {}

  onClickLogin() {
    this.formData.markAllAsTouched();
    if (this.formData.invalid || this.isLoading()) return;

    const username = this.formData.get('username')!.value;
    const password = this.formData.get('password')!.value;

    this.isLoading.set(true);

    this.authService.login(username, password).subscribe({
      next: () => {
        this.isLoading.set(false);
        this.router.navigate(['/home']);
      },
      error: (err) => {
        this.isLoading.set(false);
        switch (err.status) {
          case 401:
            alert('username หรือ password ไม่ถูกต้อง');
            break;
          case 404:
            alert('ไม่พบผู้ใช้งานนี้ในระบบ');
            break;
          default:
            alert('เกิดข้อผิดพลาด กรุณาลองใหม่อีกครั้ง');
        }
      },
    });
  }
}
