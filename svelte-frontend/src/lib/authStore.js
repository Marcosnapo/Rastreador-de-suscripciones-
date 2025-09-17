import { writable } from 'svelte/store';

// Creamos un store "writable" (que se puede escribir) con un valor inicial de null
export const authToken = writable(null);