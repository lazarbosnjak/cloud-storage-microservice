import { Component, inject, signal, OnInit, computed } from '@angular/core';
import { DatePipe } from '@angular/common';
import { Router } from '@angular/router';
import { HttpErrorResponse } from '@angular/common/http';
import { firstValueFrom } from 'rxjs';

import { FileService } from '../../core/services/file';
import { Auth } from '../../core/services/auth';
import {
  FileMetadata,
  FolderMetadata,
  StorageMetadata,
} from '../../core/models/file-metadata';

interface SaveFilePickerWindow extends Window {
  showSaveFilePicker?: (options?: {
    suggestedName?: string;
  }) => Promise<FileSystemFileHandle>;
}

@Component({
  selector: 'app-file-browser',
  imports: [DatePipe],
  templateUrl: './file-browser.html',
})
export class FileBrowser implements OnInit {
  private readonly fileService = inject(FileService);
  private readonly router = inject(Router);
  private readonly auth = inject(Auth);

  readonly files = signal<FileMetadata[]>([]);
  readonly folders = signal<FolderMetadata[]>([]);
  readonly loading = signal(false);
  readonly downloadingFileId = signal<string | null>(null);
  readonly errorMessage = signal('');
  readonly successMessage = signal('');
  readonly selectedFileIds = signal<Set<string>>(new Set());
  readonly selectedFolderIds = signal<Set<string>>(new Set());
  readonly previewContent = signal('');
  readonly previewFileName = signal('');
  readonly showPreview = signal(false);
  readonly previewType = signal<'text' | 'image' | 'pdf'>('text');
  readonly previewImageUrl = signal('');

  readonly storage = signal<StorageMetadata | null>(null);
  readonly storageError = signal('');
  readonly storagePercentage = computed(() => {
    const storage = this.storage();
    if (!storage || Number(storage.quota) <= 0) {
        return 0;
    } return Math.max( 0, Math.min( 100, (Number(storage.used ?? 0) / Number(storage.quota)) * 100,),
    );
  });

  readonly path = signal([
    { id: 'root', name: 'My Files' },
  ]);

  ngOnInit(): void {
    void this.loadContents(this.path());
    void this.loadStorage();
  }

  private checkSession(): boolean {
    const token = sessionStorage.getItem('access_token');

    if (!token) {
      void this.router.navigate(['/sign-in']);
      return false;
    }

    return true;
  }

  private getParentId(): string {
    const current = this.path()[this.path().length - 1];

    return current.id === 'root' ? '' : current.id;
  }

  private showError(error: unknown): void {
    if (error instanceof HttpErrorResponse) {
      if (error.status === 401) {
        void this.router.navigate(['/sign-in']);
        return;
      }

      this.errorMessage.set(
        error.error?.detail || 'Request failed. Please try again.',
      );
    } else {
      this.errorMessage.set('An unexpected error occurred.');
    }
  }

  async loadContents(
    path: { id: string; name: string }[],
  ): Promise<void> {
    if (!this.checkSession()) {
      return;
    }

    this.loading.set(true);
    this.errorMessage.set('');

    try {
      const current = path[path.length - 1];

      const response = await firstValueFrom(
        this.fileService.getFolderContents(current.id),
      );

      this.files.set(response.files ?? []);
      this.folders.set(response.folders ?? []);
      this.path.set(path);
      this.selectedFileIds.set(new Set());
      this.selectedFolderIds.set(new Set());
    } catch (error) {
      this.showError(error);
    } finally {
      this.loading.set(false);
    }
  }

  openFolder(folder: FolderMetadata): void {
    this.successMessage.set('');

    void this.loadContents([
      ...this.path(),
      { id: folder.id, name: folder.name },
    ]);
  }

  goBack(): void {
    if (this.path().length > 1) {
      this.successMessage.set('');
      void this.loadContents(this.path().slice(0, -1));
    }
  }

  refresh(): void {
    this.successMessage.set('');
    void this.loadContents(this.path());
    void this.loadStorage();
  }

  async signOut(): Promise<void> {
    sessionStorage.removeItem('access_token');

    try {
      await firstValueFrom(this.auth.logout());
    } catch {
      // Sign out locally even if the backend call fails.
    }

    void this.router.navigate(['/sign-in']);
  }

  async createFolder(): Promise<void> {
    if (!this.checkSession()) {
      return;
    }

    const name = window.prompt('Enter folder name:')?.trim();

    if (!name) {
      return;
    }

    this.loading.set(true);
    this.errorMessage.set('');
    this.successMessage.set('');

    try {
      await firstValueFrom(
        this.fileService.createFolder(name, this.getParentId()),
      );

      await this.loadContents(this.path());

      this.successMessage.set('Folder created successfully.');
    } catch (error) {
      this.showError(error);
    } finally {
      this.loading.set(false);
    }
  }

  async renameFolder(folder: FolderMetadata): Promise<void> {
    if (!this.checkSession()) {
      return;
    }

    const name = window.prompt(
      'Enter new folder name:',
      folder.name,
    )?.trim();

    if (!name || name === folder.name) {
      return;
    }

    this.loading.set(true);
    this.errorMessage.set('');
    this.successMessage.set('');

    try {
      await firstValueFrom(
        this.fileService.renameFolder(folder.id, name),
      );

      await this.loadContents(this.path());

      this.successMessage.set('Folder renamed successfully.');
    } catch (error) {
      this.showError(error);
    } finally {
      this.loading.set(false);
    }
  }

  async renameFile(file: FileMetadata): Promise<void> {
    if (!this.checkSession()) {
      return;
    }

    const name = window.prompt(
      'Enter new file name:',
      file.name,
    )?.trim();

    if (!name || name === file.name) {
      return;
    }

    this.loading.set(true);
    this.errorMessage.set('');
    this.successMessage.set('');

    try {
      await firstValueFrom(
        this.fileService.renameFile(file.id, name),
      );

      await this.loadContents(this.path());

      this.successMessage.set('File renamed successfully.');
    } catch (error) {
      this.showError(error);
    } finally {
      this.loading.set(false);
    }
  }

  async uploadFile(event: Event): Promise<void> {
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0];

    input.value = '';

    if (!file || !this.checkSession()) {
      return;
    }

    if (file.size === 0) {
      this.errorMessage.set('Empty files cannot be uploaded.');
      this.successMessage.set('');
      return;
    }

    const existingFile = this.files().find(
      (item) => item.name === file.name,
    );

    if (
      existingFile &&
      !window.confirm('Upload a new version of this file?')
    ) {
      return;
    }

    this.loading.set(true);
    this.errorMessage.set('');
    this.successMessage.set('');

    try {
      await firstValueFrom(
        this.fileService.uploadFile(file, this.getParentId()),
      );

      await this.loadContents(this.path());
      await this.loadStorage();

      this.successMessage.set(
        existingFile
          ? 'New file version uploaded successfully.'
          : 'File uploaded successfully.',
      );
    } catch (error) {
      this.showError(error);
    } finally {
      this.loading.set(false);
    }
  }

  async downloadFile(file: FileMetadata): Promise<void> {
    if (!this.checkSession()) {
      return;
    }

    this.downloadingFileId.set(file.id);
    this.errorMessage.set('');
    this.successMessage.set('');

    try {
      const pickerWindow = window as SaveFilePickerWindow;
      if (!pickerWindow.showSaveFilePicker) {
        this.errorMessage.set(
          'Your browser does not support the Save As picker. ' +
            'The file will use your browser download behavior. ' +
            'Enable "Ask where to save files before downloading" or use Chrome, Edge, or Brave to choose a location.',
        );
      }

      const fileHandle = pickerWindow.showSaveFilePicker
        ? await pickerWindow.showSaveFilePicker({
            suggestedName: file.name,
          })
        : null;

      const blob = await firstValueFrom(
        this.fileService.getDownloadBlob(file.id),
      );

      if (fileHandle) {
        const writable = await fileHandle.createWritable();
        await writable.write(blob);
        await writable.close();
      } else {
        const objectUrl = URL.createObjectURL(blob);
        const link = document.createElement('a');

        link.href = objectUrl;
        link.download = file.name;
        link.style.display = 'none';

        document.body.appendChild(link);
        link.click();
        link.remove();
        URL.revokeObjectURL(objectUrl);
      }

      if (fileHandle) {
        this.successMessage.set(`Download started for ${file.name}.`);
      }
    } catch (error) {
      if (error instanceof DOMException && error.name === 'AbortError') {
        return;
      }

      this.showError(error);
    } finally {
      this.downloadingFileId.set(null);
    }
  }

  readonly allSelected = computed(() => {
    const files = this.files();
    const folders = this.folders();
    const selectedFiles = this.selectedFileIds();
    const selectedFolders = this.selectedFolderIds();
    const allFilesSelected = files.length > 0 && files.every((f) => selectedFiles.has(f.id));
    const allFoldersSelected = folders.length > 0 && folders.every((f) => selectedFolders.has(f.id));
    const hasFiles = files.length > 0;
    const hasFolders = folders.length > 0;
    if (!hasFiles && !hasFolders) return false;
    if (hasFiles && !allFilesSelected) return false;
    if (hasFolders && !allFoldersSelected) return false;
    return true;
  });

  toggleFileSelection(fileId: string): void {
    this.selectedFileIds.update((set) => {
      const next = new Set(set);
      if (next.has(fileId)) {
        next.delete(fileId);
      } else {
        next.add(fileId);
      }
      return next;
    });
  }

  toggleFolderSelection(folderId: string): void {
    this.selectedFolderIds.update((set) => {
      const next = new Set(set);
      if (next.has(folderId)) {
        next.delete(folderId);
      } else {
        next.add(folderId);
      }
      return next;
    });
  }

  toggleSelectAll(): void {
    if (this.allSelected()) {
      this.selectedFileIds.set(new Set());
      this.selectedFolderIds.set(new Set());
    } else {
      this.selectedFileIds.set(new Set(this.files().map((f) => f.id)));
      this.selectedFolderIds.set(new Set(this.folders().map((f) => f.id)));
    }
  }

  async downloadSelected(): Promise<void> {
    if (!this.checkSession()) {
      return;
    }

    const fileIds = Array.from(this.selectedFileIds());
    const folderIds = Array.from(this.selectedFolderIds());
    if (fileIds.length === 0 && folderIds.length === 0) {
      return;
    }

    this.loading.set(true);
    this.errorMessage.set('');
    this.successMessage.set('');

    try {
      const startResponse = await firstValueFrom(
        this.fileService.startBatchDownload(fileIds, folderIds),
      );
      const jobId = startResponse.job_id ?? startResponse.jobId;
      if (!jobId) {
        throw new Error('No job ID in response');
      }

      let downloadUrl = '';
      while (!downloadUrl) {
        const statusResponse = await firstValueFrom(
          this.fileService.getBatchDownloadStatus(jobId),
        );
        if (statusResponse.status === 'completed') {
          downloadUrl = statusResponse.url;
        } else {
          await new Promise((resolve) => setTimeout(resolve, 2000));
        }
      }

      const blob = await firstValueFrom(
        this.fileService.getDownloadBlobFromUrl(downloadUrl),
      );

      const objectUrl = URL.createObjectURL(blob);
      const link = document.createElement('a');
      link.href = objectUrl;
      link.download = 'files.zip';
      link.style.display = 'none';
      document.body.appendChild(link);
      link.click();
      link.remove();
      URL.revokeObjectURL(objectUrl);

      this.selectedFileIds.set(new Set());
      this.selectedFolderIds.set(new Set());
      this.successMessage.set(`Downloaded ${fileIds.length + folderIds.length} item(s) as ZIP.`);
    } catch (error) {
      this.showError(error);
    } finally {
      this.loading.set(false);
    }
  }

  isPdfFile(file: FileMetadata): boolean {
    const contentType = (file.contentType || '').toLowerCase();
    if (contentType === 'application/pdf') return true;
    const ext = file.name.split('.').pop()?.toLowerCase() || '';
    return ext === 'pdf';
  }

  isImageFile(file: FileMetadata): boolean {
    const contentType = (file.contentType || '').toLowerCase();
    if (contentType.startsWith('image/')) return true;
    const ext = file.name.split('.').pop()?.toLowerCase() || '';
    const imageExts = ['png', 'jpg', 'jpeg', 'gif', 'webp', 'svg', 'bmp', 'ico'];
    return imageExts.includes(ext);
  }

  isTextFile(file: FileMetadata): boolean {
    const contentType = (file.contentType || '').toLowerCase();
    if (contentType.startsWith('text/')) return true;
    const textTypes = [
      'application/json',
      'application/xml',
      'application/javascript',
      'application/x-sh',
    ];
    if (textTypes.includes(contentType)) return true;
    const ext = file.name.split('.').pop()?.toLowerCase() || '';
    const textExts = [
      'txt', 'md', 'json', 'xml', 'html', 'htm', 'css', 'scss',
      'js', 'ts', 'jsx', 'tsx', 'py', 'go', 'java', 'c', 'cpp', 'h',
      'cs', 'rb', 'php', 'sql', 'sh', 'bash', 'zsh', 'yaml', 'yml',
      'toml', 'ini', 'cfg', 'conf', 'log', 'env', 'gitignore',
    ];
    return textExts.includes(ext);
  }

  async previewFile(file: FileMetadata): Promise<void> {
    if (!this.checkSession()) return;

    this.errorMessage.set('');
    this.successMessage.set('');

    try {
      const urlResponse = await firstValueFrom(
        this.fileService.getDownloadUrl(file.id),
      );
      const blob = await firstValueFrom(
        this.fileService.getDownloadBlobFromUrl(urlResponse.url),
      );

      this.previewFileName.set(file.name);

      if (this.isImageFile(file)) {
        const objectUrl = URL.createObjectURL(blob);
        this.previewImageUrl.set(objectUrl);
        this.previewType.set('image');
      } else if (this.isPdfFile(file)) {
        const objectUrl = URL.createObjectURL(blob);
        this.previewImageUrl.set(objectUrl);
        this.previewType.set('pdf');
      } else {
        const text = await blob.text();
        this.previewContent.set(text);
        this.previewType.set('text');
      }

      this.showPreview.set(true);
    } catch (error) {
      this.showError(error);
    }
  }

  closePreview(): void {
    const imageUrl = this.previewImageUrl();
    if (imageUrl) {
      URL.revokeObjectURL(imageUrl);
    }
    this.showPreview.set(false);
    this.previewContent.set('');
    this.previewFileName.set('');
    this.previewImageUrl.set('');
    this.previewType.set('text');
  }

  async loadStorage(): Promise<void> {
  if (!this.checkSession()) {
    return;
  }

  this.storageError.set('');

  try {
    const response = await firstValueFrom(
      this.fileService.getStorage(),
    );

    this.storage.set(response);
  } catch (error) {
    this.storage.set(null);

    if (error instanceof HttpErrorResponse && error.status === 401) {
      void this.router.navigate(['/sign-in']);
      return;
    }

    this.storageError.set('Failed to load storage information.');
  }
}

formatBytes(value: string): string {
  const bytes = Number(value ?? 0);

  if (bytes >= 1024 ** 3) {
    return `${(bytes / 1024 ** 3).toFixed(2)} GB`;
  }

  if (bytes >= 1024 ** 2) {
    return `${(bytes / 1024 ** 2).toFixed(2)} MB`;
  }

  if (bytes >= 1024) {
    return `${(bytes / 1024).toFixed(2)} KB`;
  }

  return `${bytes} B`;
}
}