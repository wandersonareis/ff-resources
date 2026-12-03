import * as LogService from '@/bindings/ffresources/apps/ff13/backend/service/logservice';
import type { Entry } from '@/bindings/ffresources/internal/platform/uilog/models';

export async function History(): Promise<Entry[]> {
  return (await LogService.History()) ?? [];
}

export async function ClearLog(): Promise<void> {
  await LogService.ClearLog();
}

export async function WriteLog(
  level: string,
  message: string,
  fields?: Record<string, unknown>,
): Promise<void> {
  await LogService.WriteLog(level, message, fields ?? {});
}
