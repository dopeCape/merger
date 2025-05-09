import { ApiClient } from "./apiClient";
export class Tasks {
  private client: ApiClient;
  constructor(client: ApiClient) {
    this.client = client;
  }
  async enqeue() {
  }
}

