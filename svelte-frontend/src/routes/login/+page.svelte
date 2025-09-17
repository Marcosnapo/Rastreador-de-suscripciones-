<script>
  import { authToken } from '../../lib/authStore.js';
  import axios from 'axios';
  import { goto } from '$app/navigation'; // Este es el "useNavigate" de SvelteKit

  let email = '';
  let password = '';

  // La URL de nuestra API de Go
  const API_URL = 'https://turbo-potato-69p64wx54699f7r4-8080.app.github.dev';

  const handleSubmit = async () => {
    try {
      const response = await axios.post(`${API_URL}/login`, {
        email: email,
        password: password
      });

      authToken.set(response.data.token); // Guardamos el token en nuestro store
      goto('/dashboard'); // Redirigimos al dashboard

    } catch (error) {
      console.error('Login failed:', error);
      alert('Credenciales inválidas');
    }
  };
</script>

<div class="flex items-center justify-center min-h-screen bg-gray-100">
  <div class="w-full max-w-md p-8 space-y-6 bg-white rounded-lg shadow-md">
    <h1 class="text-3xl font-bold text-center text-gray-900">Login (Svelte)</h1>
    <form on:submit|preventDefault={handleSubmit} class="space-y-6">
      <div>
        <label class="block text-sm font-medium text-gray-700">Email:</label>
        <input
          type="email"
          bind:value={email}
          required
          class="w-full px-3 py-2 mt-1 border border-gray-300 rounded-md shadow-sm"
        />
      </div>
      <div>
        <label class="block text-sm font-medium text-gray-700">Password:</label>
        <input
          type="password"
          bind:value={password}
          required
          class="w-full px-3 py-2 mt-1 border border-gray-300 rounded-md shadow-sm"
        />
      </div>
      <button type="submit" class="w-full py-2 px-4 font-semibold text-white bg-blue-600 rounded-md">
        Login
      </button>
    </form>
  </div>
</div>

<style>
  :global(body) {
    /* También podemos usar CSS global si queremos */
    background-color: #f3f4f6; /* bg-gray-100 */
  }
</style>