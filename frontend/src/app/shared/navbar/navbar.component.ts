import { AsyncPipe } from '@angular/common';
import { Component, inject, input } from '@angular/core';
import { Router } from '@angular/router';
import { map } from 'rxjs';

@Component({
  selector: 'app-navbar',
  standalone: true,
  imports: [AsyncPipe],
  templateUrl: './navbar.component.html',
  styleUrl: './navbar.component.css',
})
export class NavbarComponent {
  private router = inject(Router);
  navItems = [
    {
      path: '/home',
      name: 'IT 02-3',
    },
    {
      path: '/login',
      name: 'IT 02-1',
    },
    {
      path: '/register',
      name: 'IT 02-2',
    },
  ];

  currentLabel$ = this.router.events.pipe(
    map(() => {
      const currentRoute = this.router.url;
      const currentNavItem = this.navItems.find((item) => item.path === currentRoute);
      return currentNavItem ? currentNavItem.name : '';
    }),
  );
}
