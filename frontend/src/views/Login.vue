<script setup>
import { ref } from 'vue';
import { useRouter } from 'vue-router';
import client from '../api/client';

const router = useRouter();
const isLogin = ref(true);
const loading = ref(false);
const error = ref('');

const form = ref({
  username: '',
  email: '',
  password: '',
});

const toggleMode = () => {
  isLogin.value = !isLogin.value;
  error.value = '';
  form.value = { username: '', email: '', password: '' };
};

const handleSubmit = async () => {
  loading.value = true;
  error.value = '';

  try {
    const endpoint = isLogin.value ? '/auth/login' : '/auth/register';
    const payload = isLogin.value 
      ? { username: form.value.username, password: form.value.password }
      : form.value;

    const response = await client.post(endpoint, payload);

    if (isLogin.value) {
      localStorage.setItem('token', response.data.token);
      router.push('/');
    } else {
      // Auto login after register or ask to login
      isLogin.value = true;
      error.value = 'Registration successful! Please login.';
    }
  } catch (err) {
    error.value = err.response?.data?.error || 'An error occurred';
  } finally {
    loading.value = false;
  }
};
</script>

<template>
  <div class="auth-container">
    <div class="glass-panel auth-card">
      <h2>{{ isLogin ? 'Welcome Back' : 'Join Us' }}</h2>
      <form @submit.prevent="handleSubmit">
        <div class="form-group">
          <label>Username</label>
          <input v-model="form.username" type="text" required placeholder="Enter username" />
        </div>
        
        <div v-if="!isLogin" class="form-group">
          <label>Email</label>
          <input v-model="form.email" type="email" required placeholder="Enter email" />
        </div>

        <div class="form-group">
          <label>Password</label>
          <input v-model="form.password" type="password" required placeholder="Enter password" />
        </div>

        <div v-if="error" class="error-msg">{{ error }}</div>

        <button type="submit" class="btn full-width" :disabled="loading">
          {{ loading ? 'Processing...' : (isLogin ? 'Login' : 'Register') }}
        </button>
      </form>

      <div class="toggle-text">
        <span v-if="isLogin">
          Don't have an account? <a href="#" @click.prevent="toggleMode">Sign up</a>
        </span>
        <span v-else>
          Already have an account? <a href="#" @click.prevent="toggleMode">Login</a>
        </span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.auth-container {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 80vh;
}

.auth-card {
  width: 100%;
  max-width: 400px;
  text-align: center;
}

h2 {
  margin-bottom: 2rem;
  font-weight: 300;
  font-size: 2rem;
}

.form-group {
  text-align: left;
  margin-bottom: 1rem;
}

.form-group label {
  display: block;
  margin-bottom: 0.5rem;
  font-size: 0.9rem;
  color: #94a3b8;
}

.full-width {
  width: 100%;
  margin-top: 1rem;
}

.error-msg {
  color: #f87171;
  font-size: 0.9rem;
  margin-bottom: 1rem;
}

.toggle-text {
  margin-top: 1.5rem;
  font-size: 0.9rem;
  color: #94a3b8;
}

.toggle-text a {
  color: var(--primary-color);
  text-decoration: none;
}
</style>
