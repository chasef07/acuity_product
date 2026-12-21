const expectedOfficeUsers = 30
const tokenBurstAllowancePerUser = 10

export function authRateLimitOptions() {
  return {
    enabled: true,
    customRules: {
      "/token": {
        window: 10,
        max: expectedOfficeUsers * tokenBurstAllowancePerUser,
      },
    },
  } as const
}
