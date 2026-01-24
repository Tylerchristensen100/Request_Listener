<template>
  <h1>Request Listener</h1>

  <main id="app-container">
    <form @submit.prevent="registerWebSocket">
      <input type="text" placeholder="Domain or IP Address" v-model="filterText" />
      <input type="button" value="Filter" @click="registerWebSocket" />
      <input type="button" value="Clear" @click="clear" />
    </form>

    <table id="requests">
      <thead>
        <tr>
          <th>Method</th>
          <th>Origin</th>
          <th>Path</th>
          <th>Params</th>
          <th>IP Address</th>
          <th>Time</th>
          <th>Actions</th>
        </tr>
      </thead>
      <tbody>
        <Request v-for="request in requests" :key="request.timestamp" :request="request" @show-modal="openModal" />
      </tbody>
    </table>

    <!-- Modal Component -->
    <Modal :isOpen="isModalOpen" :data="modalData" @close-modal="isModalOpen = false" />
  </main>
</template>

<script>
import Request from './components/Request.vue';
import Modal from './components/Modal.vue';
export default {
  data() {
    return {
      requests: [],
      filterText: '',
      socket: null,
      isModalOpen: false,
      modalData: null
    };
  },
  computed: {

  },
  methods: {
    openModal(data) {
      this.modalData = data;
      this.isModalOpen = true;
    },
    addRequest(newRequest) {
      this.requests.push(newRequest);
    },
    registerWebSocket() {
      const domain = this.validateDomain();
      if (!domain) {
        alert("Please enter a valid domain.");
        return;
      }

      const socket = new WebSocket(`${import.meta.env.PROD ? 'wss://' : 'ws://'}${import.meta.env.VITE_DOMAIN}/ws?domain=${encodeURIComponent(domain)}`);

      socket.addEventListener('message', (event) => {
        const data = JSON.parse(event.data);
        console.log('Message from server ', data);
        if (data.type == 'request_added') {
          this.addRequest(data.data);
        }
      });

      socket.addEventListener('open', (event) => {
        console.log('WebSocket is connected.');
      });

      socket.addEventListener('close', (event) => {
        console.log('WebSocket is closed.');
      });

      socket.addEventListener('error', (event) => {
        console.error('WebSocket error:', event);
      });

      this.socket = socket;
    },
    validateDomain() {
      let domain = this.filterText.trim().toLowerCase();

      try {
        if (domain.includes('://')) {
          domain = new URL(domain).hostname;
        } else if (domain.includes('/')) {
          domain = domain.split('/')[0];
        }
      } catch (e) {
        console.error("Invalid domain format");
        return null;
      }
      return domain;
    },
    clear() {
      this.requests = [];
      this.filterText = '';
      if (this.socket) {
        this.socket.close();
        this.socket = null;
      }
    }
  },
  listeners: {
    'show-modal'(data) {
      this.modalData = data;
      this.isModalOpen = true;
    }
  },
  created() { },
  components: {
    Request,
    Modal
  }
};
</script>

<style scoped lang="scss">
h1 {
  text-align: left;
  margin-block: 20px;
  margin-inline: 20px 30px;
}

#app-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  /* Centers children horizontally */
  justify-content: flex-start;
  min-height: 100vh;
  padding: 20px;
  width: 100%;

  form {
    display: flex;
    flex-direction: row;
    align-items: center;
    height: 40px;
    gap: 10px;
    width: 100%;
    max-width: 600px;
    margin-inline: auto;
    margin-bottom: 20px;


    input {
      height: 100%;
      font-size: 16px;
      padding: 0 10px;
      border-radius: 12px;
      border: 1px solid #ccc;

      &[type="button"] {
        cursor: pointer;
        background-color: #4CAF50;
        color: white;
        border: none;
        transition: background-color 0.3s ease;

        &:hover {
          background-color: #45a049;
        }
      }

      &[type="text"] {
        flex: 1;
      }
    }
  }

  #requests {
    width: 100%;
    max-width: 1200px;
    margin: 0 auto;
    border-collapse: collapse;
    table-layout: fixed;
    --vertical-border: 1px solid #626262;
     
      

    th,
    td {
      padding: 12px 8px;
      text-align: left;
      border-bottom: 1px solid #eee;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
      text-align: center;
      border-left: var(--vertical-border);
      border-right: var(--vertical-border);
    }

    /* Define exact widths for each column */
    th:nth-child(1) {
      width: 80px;
    }

    /* Method */
    th:nth-child(2) {
      width: 150px;
    }

    /* Origin */
    th:nth-child(3) {
      width: 20%;
    }

    /* Path (flexible) */
    th:nth-child(4) {
      width: 20%;
    }

    /* Params (flexible) */
    th:nth-child(5) {
      width: 130px;
    }

    /* IP Address */
    th:nth-child(6) {
      width: 160px;
    }

    /* Time */
    th:nth-child(7) {
      width: 180px;
    }

    /* Actions */
  }
}
</style>
