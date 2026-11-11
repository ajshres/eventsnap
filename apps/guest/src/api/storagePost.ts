import type { QueueStorage } from "./uploadQueue";

/** S3 presigned POST via XHR (for upload progress). Never logs the URL or fields (SEC-5). */
export const xhrStorage: QueueStorage = {
  post(ticket, file, onProgress) {
    return new Promise<void>((resolve, reject) => {
      const form = new FormData();
      for (const [k, v] of Object.entries(ticket.fields)) form.append(k, v);
      form.append("file", file); // S3 requires the file to be the last field
      const xhr = new XMLHttpRequest();
      xhr.open("POST", ticket.url);
      xhr.upload.onprogress = (e) => {
        if (e.lengthComputable && e.total > 0) onProgress(e.loaded / e.total);
      };
      xhr.onload = () => {
        if (xhr.status >= 200 && xhr.status < 300) {
          onProgress(1);
          resolve();
        } else {
          reject({ retryable: xhr.status >= 500 || xhr.status === 0 });
        }
      };
      xhr.onerror = () => reject({ retryable: true });
      xhr.ontimeout = () => reject({ retryable: true });
      xhr.send(form);
    });
  },
};
