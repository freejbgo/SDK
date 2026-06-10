import type { ChallengeInfo } from '../types.js';

/**
 * 挑战验证处理器 — 当服务端返回 403 + challenge 头时，
 * 自动触发人机验证流程。
 */
export class ChallengeHandler {
  private pendingChallenges = new Map<string, Promise<string>>();

  async handle(
    response: Response,
    onChallenge?: (info: ChallengeInfo) => Promise<string>,
  ): Promise<string | null> {
    if (response.status !== 403) return null;

    const challengeType = response.headers.get('X-Shield-Challenge-Type');
    const challengeId = response.headers.get('X-Shield-Challenge-Id');
    if (!challengeType || !challengeId) return null;

    if (this.pendingChallenges.has(challengeId)) {
      return this.pendingChallenges.get(challengeId)!;
    }

    const challenge: ChallengeInfo = {
      type: challengeType as ChallengeInfo['type'],
      challengeId,
      payload: await this.parsePayload(response),
    };

    if (!onChallenge) {
      throw new Error(
        `[ShieldCDN] Challenge required (${challengeType}) but no onChallenge handler provided`,
      );
    }

    const promise = onChallenge(challenge);
    this.pendingChallenges.set(challengeId, promise);

    try {
      return await promise;
    } finally {
      this.pendingChallenges.delete(challengeId);
    }
  }

  private async parsePayload(response: Response): Promise<Record<string, unknown>> {
    try {
      return await response.clone().json();
    } catch {
      return {};
    }
  }
}
