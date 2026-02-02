<script setup>
import { ref, onMounted } from 'vue';
import client from '../api/client';
import { useRouter } from 'vue-router';

const diaries = ref([]);
const loading = ref(true);
const router = useRouter();

const fetchDiaries = async () => {
  try {
    const response = await client.get('/diaries/');
    diaries.value = response.data.data.reverse(); // Show newest first
  } catch (err) {
    console.error(err);
  } finally {
    loading.value = false;
  }
};

const formatDate = (dateString) => {
  return new Date(dateString).toLocaleDateString('en-US', {
    weekday: 'short',
    month: 'short',
    day: 'numeric',
  });
};

const goToEdit = (id) => {
  router.push(`/edit/${id}`);
};

onMounted(fetchDiaries);
</script>

<template>
  <div class="dashboard">
    <header class="header">
      <h1>Your Diaries</h1>
    </header>

    <div v-if="loading" class="loading">Loading...</div>

    <div v-else-if="diaries.length === 0" class="empty-state">
      <p>No diaries found.</p>
      <router-link to="/new" class="btn">Write your first entry</router-link>
    </div>

    <div v-else class="diary-grid">
      <div 
        v-for="diary in diaries" 
        :key="diary.id" 
        class="glass-panel diary-card"
        @click="goToEdit(diary.id)"
      >
        <div class="card-header">
          <span class="mood-badge" v-if="diary.mood">{{ diary.mood }}</span>
          <span class="date">{{ formatDate(diary.created_at) }}</span>
        </div>
        <h3>{{ diary.title }}</h3>
        <p class="preview">{{ diary.content.substring(0, 100) }}...</p>
      </div>
    </div>
  </div>
</template>

<style scoped>
.diary-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 1.5rem;
}

.diary-card {
  cursor: pointer;
  transition: transform 0.2s, background 0.2s;
}

.diary-card:hover {
  transform: translateY(-5px);
  background: rgba(30, 41, 59, 0.8);
}

.card-header {
  display: flex;
  justify-content: space-between;
  margin-bottom: 1rem;
  font-size: 0.85rem;
  color: #94a3b8;
}

.mood-badge {
  background: rgba(56, 189, 248, 0.2);
  color: #38bdf8;
  padding: 0.2rem 0.6rem;
  border-radius: 1rem;
}

h3 {
  margin-bottom: 0.5rem;
  font-size: 1.2rem;
}

.preview {
  color: #cbd5e1;
  font-size: 0.95rem;
  line-height: 1.5;
}

.empty-state {
  text-align: center;
  padding: 4rem;
  color: #94a3b8;
}
</style>
