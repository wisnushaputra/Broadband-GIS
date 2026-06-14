import axios from 'axios';

const api = axios.create({
  baseURL: '/api/v1',
  headers: {
    'Content-Type': 'application/json',
  },
});

// We'll add JWT interceptors later in Phase 10/11 when auth is connected to UI
// For now, this is just a basic instance.

export default api;
