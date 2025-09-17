<script>
  import axios from 'axios';
  import { goto } from '$app/navigation';

  let email = '';
  let password = '';
  const API_URL = 'https://turbo-potato-69p64wx54699f7r4-8080.app.github.dev';

  const handleSubmit = async () => {
    try {
      // 1. Llama al endpoint de registro
      await axios.post(`${API_URL}/users`, {
        email: email,
        password: password
      });

      alert('¡Registro exitoso! Ahora inicia sesión.');
      goto('/login'); // 2. Envía al usuario a la página de login

    } catch (error) {
      console.error('Registro falló:', error);
      alert('Error en el registro. Intenta de nuevo.');
    }
  };
</script>

<div class="flex items-center justify-center min-h-screen bg-gray-100">
  <div class="w-full max-w-md p-8 space-y-6 bg-white rounded-lg shadow-md">
    <h1 class="text-3xl font-bold text-center text-gray-900">Crear Cuenta (Svelte)</h1>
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
        Registrarse
      </button>
    </form>
  </div>
</div>