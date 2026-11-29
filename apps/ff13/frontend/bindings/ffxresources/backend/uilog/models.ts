export interface Entry {
  time: number;
  level: string;
  action?: string;
  message: string;
  path?: string;
  status?: string;
  event?: string;
  operation_id?: string;
  result?: string;
  duration_ms?: number;
  error_code?: string;
  total?: number;
  processed?: number;
  written?: number;
  failed?: number;
  skipped?: number;
  changed_texts?: number;
}
