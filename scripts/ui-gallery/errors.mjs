// Errors that end the run with exit code 2 (usage, browser or sign-in problems).

export class GalleryError extends Error {
  constructor(message) {
    super(message);
    this.name = "GalleryError";
  }
}
