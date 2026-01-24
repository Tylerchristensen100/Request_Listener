<template>
    <tr class="request" :data-method="request.Method" :data-origin="request.Origin" :data-path="request.Path">
        <td><span class="method">{{ request.Method }}</span></td>
        <td><span class="origin">{{ request.Origin }}</span></td>
        <td><span class="path">{{ request.Path }}</span></td>
        <td><span class="params">{{ params }}</span></td>
        <td><span class="ip">{{ request.IPAddress }}</span></td>
        <td><span class="time">{{ formattedTime }}</span></td>
        <td>
            <div class="actions">
                <button @click="displayHeaders">Headers</button>
                <button v-if="hasBody" @click="displayBody" class="body-button">Body</button>
                <dialog class="headers-modal" ref="headersModal">
                    <div class="modal-content">
                        <h2>Request Headers</h2>
                        <pre>{{ headers }}</pre>
                        <div class="actions">
                            <button class="close" @click="$refs.headersModal.close()">Close</button>
                        </div>
                    </div>
                </dialog>
            </div>
        </td>
    </tr>
</template>

<script>
export default {
    props: {
        request: {
            type: Object,
            required: true
        }
    },
    emits: ['show-modal'],
    computed: {
        formattedTime() {
            return new Date(this.request.Timestamp).toLocaleString();
        },
        hasBody() {
            return this.request.Body && this.request.Body.length > 0;
        },
        params() {
            return this.request.QueryParams ? Object.keys(this.request.QueryParams).map(key => `${key}=${this.request.QueryParams[key]}`).join(', ') : '';
        },
        headers() {
            return this.request.Headers ? Object.keys(this.request.Headers).map(key => `${key}: ${this.request.Headers[key]}`).join('\n') : '';
        }
    },
    methods: {
        displayBody() {
            this.$emit('show-modal', this.request.Body);
            const decoded = atob(this.request.Body);
        },
        displayHeaders() {
            this.$refs.headersModal.showModal();
        }
    }
};
</script>


<style lang="scss">
tr.request {
    border-bottom: 1px solid #eee;
    padding: 10px 0;

    td {
        overflow: hidden;
        text-overflow: ellipsis;
        padding: 4px;
        text-align: center;
        border-left: var(--vertical-border);
        border-right: var(--vertical-border);
    }

    .method {
        font-weight: bold;
        margin-right: 15px;
        width: 80px;
        text-transform: uppercase;
    }

    .origin {
        margin-right: 15px;
        width: 200px;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .path {
        flex: 1;
        margin-right: 15px;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .params {
        margin-right: 15px;
        width: 150px;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .ip {
        margin-right: 15px;
        width: 120px;
    }

    .time {
        width: 160px;
        text-align: right;
        color: #aaa;
        font-size: 0.9em;
    }

    td:has(> .actions) {
        padding: 0;
        max-width: 220px;
        width: 100%;
        display: flex;
    }

    .actions {
        width: 200px;
        margin-block: 10px;
        margin-inline: 8px;
        display: flex;
        flex-direction: row;
        gap: 8px;
        justify-content: space-around;

        button {
            display: inline-block;
            padding: 10px 20px;
            border: none;
            border-radius: 4px;
            background-color: var(--primary-color);
        }

        .body-button {
            background-color: #11e81c;
        }
    }

    .headers-modal {
        border: none;
        border-radius: 8px;
        box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
        padding: 20px;
        max-width: 90vw;
        width: 100%;
        background-color: var(--background-color);
        color: var(--text-color);

   

        pre {
            text-align: left;
            white-space: pre-wrap;
            word-wrap: break-word;
            overflow-y: auto;
            line-height: 1.4em;
        }



        .actions {
            width: 100%;
            justify-content: flex-end;

            .close {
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
}
</style>
