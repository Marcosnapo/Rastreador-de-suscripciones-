<script>
  import { onMount } from 'svelte';
  import { authToken } from '../../lib/authStore.js';
  import { goto } from '$app/navigation';
  import api from '../../lib/api.js'; // ¡Nuestro nuevo cliente de API!

  let subscriptions = [];
  let isLoading = true;

  // onMount se ejecuta solo en el navegador, después de que el componente se carga
  onMount(async () => {
    let currentToken;
    const unsubscribe = authToken.subscribe(value => {
      currentToken = value;
    });
    unsubscribe(); // Nos desuscribimos para solo obtener el valor una vez

    // 1. LÓGICA DE PROTECCIÓN DE RUTA
    if (!currentToken) {
      goto('/login');
      return;
    }

    // 2. LÓGICA DE OBTENER DATOS
    try {
      const response = await api.get('/subscriptions');
      subscriptions = response.data;
      isLoading = false;
    } catch (error) {
      console.error("Error al cargar suscripciones:", error);
      isLoading = false;
    }
  });

  function handleLogout() {
    authToken.set(null); // Borramos el token del store
    goto('/login');
  }
</script>

<div class="max-w-4xl mx-auto p-8">
  <div class="flex justify-between items-center mb-6">
    <h1 class="text-3xl font-bold">Dashboard (Svelte)</h1>
    <button on:click={handleLogout} class="bg-red-500 hover:bg-red-700 text-white font-bold py-2 px-4 rounded">
      Cerrar Sesión
    </button>
  </div>

  <h2 class="text-2xl font-semibold mb-4">Mis Suscripciones</h2>

  {#if isLoading}
    <p>Cargando...</p>
  {:else}
    <ul class="space-y-3">
      {#each subscriptions as sub (sub.id)}
        <li class="bg-gray-50 p-4 rounded-lg shadow-sm flex justify-between items-center">
          <p>{sub.company_name} - ${sub.amount}</p>
        </li>
      {/each}
    </ul>
  {/if}
</div>