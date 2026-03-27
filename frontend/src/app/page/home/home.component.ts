import { Component } from '@angular/core';
import { AuthService } from '../../services/api/auth.service';

@Component({
  selector: 'app-home',
  imports: [],
  templateUrl: './home.component.html',
  styleUrl: './home.component.css',
})
export class HomeComponent {
  username = '';
  constructor(private authService: AuthService) {}

  ngOnInit() {
    this.username = this.authService.username();
  }
}
