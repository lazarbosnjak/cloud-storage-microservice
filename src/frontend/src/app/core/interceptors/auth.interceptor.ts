import {
  HttpInterceptorFn,
  HttpErrorResponse,
  HttpRequest,
  HttpHandlerFn,
  HttpEvent,
  HttpResponse,
} from '@angular/common/http';
import { inject } from '@angular/core';
import { Router } from '@angular/router';
import {
  catchError,
  switchMap,
  throwError,
  BehaviorSubject,
  filter,
  take,
  Observable,
} from 'rxjs';

let isRefreshing = false;
const refreshTokenSubject = new BehaviorSubject<string | null>(null);

export const authInterceptor: HttpInterceptorFn = (req, next) => {
  const router = inject(Router);

  // Only API requests use the user token. Presigned storage URLs authenticate
  // with their query string and must not receive an Authorization header.
  if (!req.url.startsWith('/api/') || req.url.includes('/api/auth/')) {
    return next(req);
  }

  const token = sessionStorage.getItem('access_token');
  const authReq = token
    ? req.clone({ setHeaders: { Authorization: `Bearer ${token}` } })
    : req;

  return next(authReq).pipe(
    catchError((error) => {
      if (error instanceof HttpErrorResponse && error.status === 401) {
        return handle401Error(authReq, next, router);
      }
      return throwError(() => error);
    }),
  );
};

function handle401Error(
  req: HttpRequest<unknown>,
  next: HttpHandlerFn,
  router: Router,
): Observable<HttpEvent<unknown>> {
  if (!isRefreshing) {
    isRefreshing = true;
    refreshTokenSubject.next(null);

    // Create a proper refresh request with credentials to send the refresh cookie
    const refreshReq = new HttpRequest('POST', '/api/auth/refresh', null, {
      withCredentials: true,
    });

    return next(refreshReq).pipe(
      filter((event) => event instanceof HttpResponse),
      switchMap((event) => {
        const httpResponse = event as HttpResponse<{
          access_token?: string;
          accessToken?: string;
        }>;
        const body = httpResponse.body;
        const newToken = body?.access_token ?? body?.accessToken;
        if (!newToken) {
          return throwError(() => new Error('No access token in refresh response'));
        }
        isRefreshing = false;
        sessionStorage.setItem('access_token', newToken);
        refreshTokenSubject.next(newToken);
        // Retry the original request with the new token
        const retryReq = req.clone({
          setHeaders: { Authorization: `Bearer ${newToken}` },
        });
        return next(retryReq);
      }),
      catchError((refreshError) => {
        isRefreshing = false;
        sessionStorage.removeItem('access_token');
        router.navigate(['/sign-in']);
        return throwError(() => refreshError);
      }),
    );
  } else {
    // Another request is already refreshing — wait for the new token
    return refreshTokenSubject.pipe(
      filter((token) => token !== null),
      take(1),
      switchMap((token) => {
        const retryReq = req.clone({
          setHeaders: { Authorization: `Bearer ${token}` },
        });
        return next(retryReq);
      }),
    );
  }
}
