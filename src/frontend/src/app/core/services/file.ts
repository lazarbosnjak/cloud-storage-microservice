import { Injectable, inject } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable, map, switchMap } from 'rxjs';
import {
  FolderContents,
  FolderMetadata,
  FileMetadata,
  StorageMetadata,
} from '../models/file-metadata';

export interface PresignUploadResponse {
  fileId: string;
  uploadUrl: string;
  headers: Record<string, string>;
  grantToken: string;
}

interface PresignUploadApiResponse {
  fileId?: string;
  file_id?: string;
  uploadUrl?: string;
  upload_url?: string;
  grantToken?: string;
  grant_token?: string;
  headers?: Record<string, string>;
}

export interface PresignDownloadResponse {
  url: string;
  expiresAt: string;
}

@Injectable({
  providedIn: 'root',
})
export class FileService {
  private readonly http = inject(HttpClient);

  private getHeaders() {
    return {
      Authorization: `Bearer ${sessionStorage.getItem('access_token')}`,
    };
  }

  getFolderContents(folderId: string): Observable<FolderContents> {
    return this.http.get<FolderContents>(
      `/api/folders/${encodeURIComponent(folderId)}/contents`,
      {
        headers: this.getHeaders(),
      },
    );
  }

  createFolder(
    name: string,
    parentId: string,
  ): Observable<FolderMetadata> {
    return this.http.post<FolderMetadata>(
      '/api/folders',
      {
        name,
        parentId,
      },
      {
        headers: this.getHeaders(),
      },
    );
  }

  renameFolder(id: string, name: string): Observable<void> {
    return this.http.patch<void>(
      `/api/folders/${encodeURIComponent(id)}/name`,
      {
        name,
      },
      {
        headers: this.getHeaders(),
      },
    );
  }

  renameFile(id: string, name: string): Observable<void> {
    return this.http.patch<void>(
      `/api/files/${encodeURIComponent(id)}/name`,
      {
        name,
      },
      {
        headers: this.getHeaders(),
      },
    );
  }

  uploadFile(file: File, parentId: string): Observable<FileMetadata> {
    return this.presignUpload(file, parentId).pipe(
      switchMap((grant) =>
        this.http
          .put(grant.uploadUrl, file, {
            headers: grant.headers,
            responseType: 'text',
            withCredentials: false,
          })
          .pipe(
            switchMap(() =>
              this.confirmUpload(grant.fileId, grant.grantToken),
            ),
          ),
      ),
    );
  }

  presignUpload(file: File, parentId: string): Observable<PresignUploadResponse> {
    return this.http
      .post<PresignUploadApiResponse>(
        '/api/files/presign',
        {
          name: file.name,
          size: file.size,
          content_type: file.type || 'application/octet-stream',
          parent_id: parentId,
        },
        {
          headers: this.getHeaders(),
        },
      )
      .pipe(
        map((response) => {
          const fileId = response.fileId ?? response.file_id;
          const uploadUrl = response.uploadUrl ?? response.upload_url;
          const grantToken = response.grantToken ?? response.grant_token;

          if (!fileId || !uploadUrl || !grantToken) {
            throw new Error('Invalid presign upload response.');
          }

          return {
            fileId,
            uploadUrl,
            grantToken,
            headers: response.headers ?? {},
          };
        }),
      );
  }

  confirmUpload(fileId: string, grantToken: string): Observable<FileMetadata> {
    return this.http.post<FileMetadata>(
      `/api/files/${encodeURIComponent(fileId)}/confirm`,
      { grantToken },
      {
        headers: this.getHeaders(),
      },
    );
  }

  getDownloadUrl(fileId: string): Observable<PresignDownloadResponse> {
    return this.http.get<PresignDownloadResponse>(
      `/api/files/${encodeURIComponent(fileId)}/download`,
      {
        headers: this.getHeaders(),
      },
    );
  }

  getDownloadBlob(fileId: string): Observable<Blob> {
    return this.getDownloadUrl(fileId).pipe(
      switchMap((response) =>
        this.http.get(response.url, {
          responseType: 'blob',
          withCredentials: false,
        }),
      ),
    );
  }

  startBatchDownload(fileIds: string[], folderIds: string[]): Observable<{ job_id?: string; jobId?: string }> {
    return this.http.post<{ job_id?: string; jobId?: string }>(
      '/api/files/batch-download',
      { file_ids: fileIds, folder_ids: folderIds },
      {
        headers: this.getHeaders(),
      },
    );
  }

  getBatchDownloadStatus(jobId: string): Observable<{ status: string; url: string }> {
    return this.http.get<{ status: string; url: string }>(
      `/api/files/batch-download/${encodeURIComponent(jobId)}`,
      {
        headers: this.getHeaders(),
      },
    );
  }

  getDownloadBlobFromUrl(url: string): Observable<Blob> {
    return this.http.get(url, {
      responseType: 'blob',
      withCredentials: false,
    });
  }

  getStorage(): Observable<StorageMetadata> {
  return this.http.get<StorageMetadata>(
    '/api/users/storage',
      {
       headers: this.getHeaders(),
      },
    );
  }
}