<template>
    <dialog id="body-modal" ref="bodyModal" v-show="isOpen" @close="closeModal">
        <div class="modal-content">
            <header>
                <h2>Request Body</h2>
            </header>
            <select @change="updateContent">
                <option value="json">JSON</option>
                <option value="xml">XML</option>
                <option value="raw">Raw</option>
                <option value="base64">Base64 Decoded</option>
            </select>
            <div class="modal-body">
                <vue-json-pretty v-if="contentType === 'json'" :data="jsonData" />
                <pre v-else-if="contentType === 'xml'">{{ xmlData }}</pre>
                <pre v-else-if="contentType === 'base64'">{{ base64Data }}</pre>
                <pre v-else>{{ data }}</pre>
            </div>

            <div class="actions">
                <button @click="closeModal">Close</button>
            </div>
        </div>
    </dialog>
</template>

<script>
import VueJsonPretty from 'vue-json-pretty';
import 'vue-json-pretty/lib/styles.css';
export default {
    name: 'Modal',
    props: {
        isOpen: {
            type: Boolean,
            required: true
        },
        data: {
            type: String,
            default: () => ('')
        }
    },
    data() {
        return {
            contentType: 'json'
        }
    },
    watch: {
        isOpen(newValue) {
            if (newValue) {
                this.$refs.bodyModal.showModal();
            } else {
                this.$refs.bodyModal.close();
            }
        }
    },
    computed: {
        jsonData() {
            try {
                const decoded = atob(this.data);
                return JSON.parse(decoded);
            } catch (e) {
                return { error: "Invalid JSON data" };
            }
        },
        base64Data() {
            return atob(this.data);
        },
        xmlData() {
            const parser = new DOMParser();
            const xmlDoc = parser.parseFromString(this.base64Data, "application/xml");
            return new XMLSerializer().serializeToString(xmlDoc);
        }
    },
    methods: {
        closeModal() {
            this.$emit('close-modal');
            this.$refs.bodyModal.close();
        },
        updateContent(event) {
            this.contentType = event.target.value;
        }
    },
    mounted() {
        if (this.isOpen) {
            this.$refs.bodyModal.close();
        }
    },
    components: {
        VueJsonPretty
    }
}
</script>

<style lang="scss">
dialog#body-modal {
    border: none;
    border-radius: 8px;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
    padding: 20px;
    max-width: 90vw;
    width: 100%;
    background-color: var(--background-color);
    color: var(--text-color);
    overflow: hidden;
    display: block;


    @media screen and (min-width: 800px) {
        max-width: 800px;
    }

    &::backdrop {
        background: rgba(0, 0, 0, 0.5);
    }

    header {
        margin-bottom: 20px;
        border-bottom: 1px solid var(--border-color);
        padding-bottom: 10px;

        h2 {
            margin: 0;
            font-size: 1.5em;
        }
    }

    select {
        margin-bottom: 20px;
        padding: 8px;
        border: 1px solid var(--border-color);
        border-radius: 4px;
        background-color: var(--input-background);
        color: var(--text-color);
        font-weight: 700;
    }

    .modal-body {
        max-height: 60vh;
        overflow-y: auto;
        background-color: var(--modal-body-background);
        padding: 15px;
        border: 1px solid var(--border-color);
        border-radius: 4px;

        pre {
            white-space: pre-wrap;
            word-wrap: break-word;
            color: var(--text-color);
        }

        :deep(.vjs-tree) {

            .vjs-tree-node.is-highlight,
            .vjs-tree-node:hover {
                background-color: #000 !important;
                color: #fff;
            }

            .vjs-key {
                color: #4CAF50
            }

            .vjs-value__string {
                color: #fff;
            }

            .vjs-tree-brackets {
                color: #ccc;
            }
        }
    }

    .actions {
        width: 100%;
        text-align: right;

        button {
            margin-top: 20px;
            padding: 10px 20px;
            border: none;
            border-radius: 4px;
            background-color: var(--danger-color);
            color: white;
            cursor: pointer;
        }
    }
}
</style>