<script setup>
import { ref, onMounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import client from '../api/client';

const route = useRoute();
const router = useRouter();
const isEdit = route.params.id ? true : false;
const loading = ref(false);

const form = ref({
  title: '',
  content: '',
  mood: '',
});

const moods = ['Happy', 'Sad', 'Excited', 'Calm', 'Tired', 'Anxious'];

const fetchDiary = async () => {
  if (!isEdit) return;
  try {
    const response = await client.get(`/diaries/${route.params.id}`);
    const { title, content, mood } = response.data.data;
    form.value = { title, content, mood };
  } catch (err) {
    console.error(err);
    router.push('/');
  }
};

const saveDiary = async () => {
  loading.value = true;
  try {
    if (isEdit) {
      await client.put(`/diaries/${route.params.id}`, form.value);
    } else {
      await client.post('/diaries/', form.value);
    }
    router.push('/');
  } catch (err) {
    alert('Failed to save diary');
  } finally {
    loading.value = false;
  }
};

onMounted(fetchDiary);
</script>

<template>
  <div class="editor-container">
    <div class="glass-panel">
      <div class="editor-header">
        <input 
          v-model="form.title" 
          type="text" 
          placeholder="Title your day..." 
          class="title-input"
        />
        <div class="mood-selector">
          <select v-model="form.mood">
            <option value="" disabled>Select Mood</option>
            <option v-for="m in moods" :key="m" :value="m">{{ m }}</option>
          </select>
        </div>
      </div>
      
      <textarea 
        v-model="form.content" 
        placeholder="Write your thoughts..." 
        class="content-input"
      ></textarea>

      <div class="actions">
        <button @click="$router.push('/')" class="btn secondary">Cancel</button>
        <button @click="saveDiary" class="btn" :disabled="loading">
          {{ loading ? 'Saving...' : 'Save Entry' }}
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.editor-container {
  max-width: 800px;
  margin: 0 auto;
}

.title-input {
  font-size: 1.5rem;
  font-weight: bold;
  background: transparent;
  border: none;
  border-bottom: 2px solid var(--glass-border);
  border-radius: 0;
  padding: 0.5rem 0;
  margin-bottom: 1.5rem;
}

.title-input:focus {
  outline: none;
  border-bottom-color: var(--primary-color);
}

.mood-selector select {
  background: rgba(0, 0, 0, 0.2);
  color: white;
  padding: 0.5rem;
  border-radius: 0.5rem;
  border: 1px solid var(--glass-border);
  outline: none;
}

.content-input {
  min-height: 400px;
  font-size: 1.1rem;
  line-height: 1.6;
  resize: vertical;
  background: rgba(0, 0, 0, 0.1);
}

.actions {
  display: flex;
  justify-content: flex-end;
  gap: 1rem;
  margin-top: 1rem;
}

.secondary {
  background: transparent;
  border: 1px solid var(--glass-border);
}

.secondary:hover {
  background: rgba(255, 255, 255, 0.1);
}
</style>
