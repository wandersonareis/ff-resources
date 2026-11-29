import type { Entry } from '../../bindings-ff13/ffresources/internal/platform/uilog/models';
import * as LogService from '../../bindings-ff13/ffresources/apps/ff13/backend/service/logservice';

export async function History(): Promise<Entry[]> {
  return (await LogService.History()) ?? [];
}

export async function ClearLog(): Promise<void> {
  await LogService.ClearLog();
}

export async function WriteLog(level: string, message: string, fields?: Record<string, unknown>): Promise<void> {
  await LogService.WriteLog(level, message, fields ?? {});
}
