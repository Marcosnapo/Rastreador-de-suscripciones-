import React, { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import api from '../api/axiosConfig';
import useAuthStore from '../store/authStore';

function DashboardPage() {
  const [subscriptions, setSubscriptions] = useState([]);
  const [companyName, setCompanyName] = useState('');
  const [amount, setAmount] = useState('');
  const logout = useAuthStore((state) => state.logout);
  const navigate = useNavigate();

  const handleLogout = () => {
    logout();
    navigate('/login');
  };

  const fetchSubscriptions = async () => {
    try {
      const response = await api.get('/subscriptions');
      setSubscriptions(response.data);
    } catch (error) {
      console.error('Error al obtener las suscripciones:', error);
    }
  };

  useEffect(() => {
    fetchSubscriptions();
  }, []);

  const handleCreateSubscription = async (e) => {
    e.preventDefault();
    try {
      // Asumimos que la categoría 1 existe para este MVP
      await api.post('/subscriptions', {
        company_name: companyName,
        amount: parseFloat(amount),
        category_id: 1,
        billing_cycle: 'monthly',
      });
      fetchSubscriptions(); // Vuelve a cargar las suscripciones para ver la nueva
      setCompanyName('');
      setAmount('');
    } catch (error) {
      console.error('Error al crear la suscripción:', error);
    }
  };

  const handleDelete = async (id) => {
    try {
      await api.delete(`/subscriptions/${id}`);
      setSubscriptions(subscriptions.filter((sub) => sub.id !== id));
    } catch (error) {
      console.error('Error al eliminar la suscripción:', error);
    }
  };

  return (
    <div className="bg-gray-100 min-h-screen p-8">
      <div className="max-w-4xl mx-auto bg-white rounded-lg shadow-md p-6">
        <div className="flex justify-between items-center mb-6">
          <h1 className="text-3xl font-bold text-gray-800">Dashboard</h1>
          <button onClick={handleLogout} className="bg-red-500 hover:bg-red-700 text-white font-bold py-2 px-4 rounded">
            Cerrar Sesión
          </button>
        </div>
        
        <div className="mb-8">
          <h2 className="text-2xl font-semibold text-gray-700 mb-4">Añadir Nueva Suscripción</h2>
          <form onSubmit={handleCreateSubscription} className="flex gap-4 items-end">
            <input type="text" className="flex-grow mt-1 block w-full px-3 py-2 bg-white border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-indigo-500" placeholder="Netflix" value={companyName} onChange={(e) => setCompanyName(e.target.value)} required />
            <input type="number" step="0.01" className="flex-grow mt-1 block w-full px-3 py-2 bg-white border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-indigo-500" placeholder="15.99" value={amount} onChange={(e) => setAmount(e.target.value)} required />
            <button type="submit" className="bg-blue-500 hover:bg-blue-700 text-white font-bold py-2 px-4 rounded">Añadir</button>
          </form>
        </div>

        <div>
          <h2 className="text-2xl font-semibold text-gray-700 mb-4">Mis Suscripciones</h2>
          <ul className="space-y-3">
            {subscriptions.map((sub) => (
              <li key={sub.id} className="bg-gray-50 p-4 rounded-lg flex justify-between items-center shadow-sm">
                <div>
                  <p className="font-semibold text-gray-800">{sub.company_name}</p>
                  <p className="text-sm text-gray-600">${sub.amount} / {sub.billing_cycle}</p>
                </div>
                <button onClick={() => handleDelete(sub.id)} className="bg-gray-200 hover:bg-gray-300 text-gray-800 font-semibold py-1 px-3 rounded text-sm">Eliminar</button>
              </li>
            ))}
          </ul>
        </div>
      </div>
    </div>
  );
}

export default DashboardPage;