import { TestBed } from '@angular/core/testing';
import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { provideRouter } from '@angular/router';

import { FileMetadata } from '../models/file-metadata';
import { authInterceptor } from '../interceptors/auth.interceptor';
import { FileService, PresignDownloadResponse } from './file';

describe('FileService', () => {
  let service: FileService;
  let httpMock: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideRouter([]),
        provideHttpClient(withInterceptors([authInterceptor])),
        provideHttpClientTesting(),
      ],
    });

    service = TestBed.inject(FileService);
    httpMock = TestBed.inject(HttpTestingController);
    sessionStorage.setItem('access_token', 'test-token');
  });

  afterEach(() => {
    httpMock.verify();
    sessionStorage.clear();
  });

  it('presigns, uploads, and confirms a file', () => {
    const file = new File(['hello'], 'hello.txt', { type: 'text/plain' });
    const metadata: FileMetadata = {
      id: 'file-1',
      name: 'hello.txt',
      size: '5',
      contentType: 'text/plain',
      parentId: 'parent-1',
      ownerId: 'owner-1',
      createdAt: '2026-01-01T00:00:00Z',
      updatedAt: '2026-01-01T00:00:00Z',
    };
    let result: FileMetadata | undefined;

    service.uploadFile(file, 'parent-1').subscribe((value) => {
      result = value;
    });

    const presign = httpMock.expectOne('/api/files/presign');
    expect(presign.request.method).toBe('POST');
    expect(presign.request.body).toEqual({
      name: 'hello.txt',
      size: 5,
      content_type: 'text/plain',
      parent_id: 'parent-1',
    });
    expect(presign.request.headers.get('Authorization')).toBe('Bearer test-token');

    presign.flush({
      file_id: 'file-1',
      upload_url: 'https://storage.example/upload',
      headers: {
        'Content-Type': 'text/plain',
        'If-None-Match': '*',
      },
      grant_token: 'grant-token',
    });

    const upload = httpMock.expectOne('https://storage.example/upload');
    expect(upload.request.method).toBe('PUT');
    expect(upload.request.body).toBe(file);
    expect(upload.request.headers.get('Content-Type')).toBe('text/plain');
    expect(upload.request.headers.get('If-None-Match')).toBe('*');
    expect(upload.request.headers.get('Authorization')).toBeNull();
    expect(upload.request.withCredentials).toBe(false);
    upload.flush('');

    const confirm = httpMock.expectOne('/api/files/file-1/confirm');
    expect(confirm.request.method).toBe('POST');
    expect(confirm.request.body).toEqual({ grantToken: 'grant-token' });
    expect(confirm.request.headers.get('Authorization')).toBe('Bearer test-token');
    confirm.flush(metadata);

    expect(result).toEqual(metadata);
  });

  it('requests a presigned download URL', () => {
    let result: PresignDownloadResponse | undefined;

    service.getDownloadUrl('file-1').subscribe((value) => {
      result = value;
    });

    const request = httpMock.expectOne('/api/files/file-1/download');
    expect(request.request.method).toBe('GET');
    expect(request.request.headers.get('Authorization')).toBe('Bearer test-token');

    const response = {
      url: 'https://storage.example/download',
      expiresAt: '2026-01-01T00:02:00Z',
    };
    request.flush(response);

    expect(result).toEqual(response);
  });

  it('downloads the presigned file as a blob without credentials', () => {
    let result: Blob | undefined;

    service.getDownloadBlob('file-1').subscribe((value) => {
      result = value;
    });

    const presign = httpMock.expectOne('/api/files/file-1/download');
    presign.flush({
      url: 'https://storage.example/download',
      expiresAt: '2026-01-01T00:02:00Z',
    });

    const download = httpMock.expectOne('https://storage.example/download');
    expect(download.request.method).toBe('GET');
    expect(download.request.responseType).toBe('blob');
    expect(download.request.withCredentials).toBe(false);
    expect(download.request.headers.get('Authorization')).toBeNull();

    const blob = new Blob(['hello'], { type: 'text/plain' });
    download.flush(blob);

    expect(result).toEqual(blob);
  });
});
