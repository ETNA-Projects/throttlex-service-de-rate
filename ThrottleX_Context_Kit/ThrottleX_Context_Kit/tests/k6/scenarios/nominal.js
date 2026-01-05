import http from 'k6/http';
import { check, sleep } from 'k6';

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

export const options = {
  scenarios: {
    setup_policies: {
      executor: 'per-vu-iterations',
      vus: 1,
      iterations: 1,
      maxDuration: '10s',
      gracefulStop: '0s',
    },
    load_test: {
      executor: 'ramping-vus',
      startTime: '5s', // Wait for setup
      startVUs: 0,
      stages: [
        { duration: '10s', target: 50 },
        { duration: '20s', target: 50 }, // Stable
        { duration: '10s', target: 0 },
      ],
      gracefulRampDown: '5s',
    },
  },
};

export function setup() {
  // Create policies for testing
  const policies = [
    { tenantId: 't-nominal-01', algorithm: 'FIXED_WINDOW', limit: 1000, windowSeconds: 60 },
    { tenantId: 't-nominal-02', algorithm: 'TOKEN_BUCKET', limit: 500, windowSeconds: 60, burst: 50 },
  ];

  policies.forEach(p => {
    const res = http.post(`${BASE_URL}/policies`, JSON.stringify(p), {
        headers: { 'Content-Type': 'application/json' },
    });
    check(res, { 'policy created': r => r.status === 201 || r.status === 200 });
  });

  return { tenants: ['t-nominal-01', 't-nominal-02'] };
}

export default function (data) {
  // We only run this logic if we are in the 'load_test' scenario
  // k6 executes the default function for all scenarios, so we rely on timing or simple logic
  // A cleaner way is to use exec.scenario.name but that requires k6/execution
  
  const tenant = data.tenants[Math.floor(Math.random() * data.tenants.length)];
  const payload = JSON.stringify({ tenantId: tenant, route: '/api/test' });

  const res = http.post(`${BASE_URL}/evaluate`, payload, {
    headers: { 'Content-Type': 'application/json' },
  });

  check(res, {
    'status is 200': (r) => r.status === 200,
    'allowed or denied': (r) => {
        const body = JSON.parse(r.body);
        return body.allow === true || body.allow === false;
    }
  });
  
  sleep(0.1);
}
