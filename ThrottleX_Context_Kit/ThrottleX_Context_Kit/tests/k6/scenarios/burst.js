import http from 'k6/http';
import { check, sleep } from 'k6';

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

export const options = {
  scenarios: {
    burst_test: {
      executor: 'ramping-arrival-rate',
      startRate: 10,
      timeUnit: '1s',
      preAllocatedVUs: 50,
      maxVUs: 100,
      stages: [
        { duration: '5s', target: 10 },   // Warm up
        { duration: '5s', target: 200 },  // 💥 SPIKE! (Exceeds limit)
        { duration: '10s', target: 10 },  // Cool down
      ],
    },
  },
};

export function setup() {
  const policy = { 
      tenantId: 't-burst-01', 
      algorithm: 'TOKEN_BUCKET', 
      limit: 50,      // 50 RPS long term 
      windowSeconds: 1, 
      burst: 100      // Allow up to 100 instantly
  };

  const res = http.post(`${BASE_URL}/policies`, JSON.stringify(policy), {
      headers: { 'Content-Type': 'application/json' },
  });
  check(res, { 'policy created': r => r.status === 201 || r.status === 200 });

  return { tenant: 't-burst-01' };
}

export default function (data) {
  const payload = JSON.stringify({ tenantId: data.tenant, route: '/api/burst' });

  const res = http.post(`${BASE_URL}/evaluate`, payload, {
    headers: { 'Content-Type': 'application/json' },
  });

  const body = JSON.parse(res.body || '{}');

  check(res, {
    'status 200': r => r.status === 200,
  });

  // We mainly just want to measure valid responses; 
  // whether allowed or blocked depends on the precise timing of the spike
}
