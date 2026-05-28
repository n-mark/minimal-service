import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  scenarios: {
    constant_load: {
      executor: 'constant-arrival-rate',
      rate: 50, // 50 RPS
      timeUnit: '1s',
      duration: '5m',
      preAllocatedVUs: 100,
      maxVUs: 200,
    },
    stress_test: {
      executor: 'ramping-arrival-rate',
      startRate: 10,
      timeUnit: '1s',
      stages: [
        { duration: '2m', target: 100 },
        { duration: '5m', target: 100 },
        { duration: '2m', target: 200 },
        { duration: '5m', target: 200 },
        { duration: '2m', target: 0 },
      ],
      preAllocatedVUs: 200,
      maxVUs: 300,
    },
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://arch.homework';

export default function () {
  const uniqueId = `${Date.now()}_${__VU}_${__ITER}`;
  
  // Create user
  const createPayload = JSON.stringify({
    username: `user_${uniqueId}`,
    firstName: `Load${__VU}`,
    lastName: `Test${__ITER}`,
    email: `user_${uniqueId}@loadtest.com`,
    phone: `+7${Math.floor(9000000000 + Math.random() * 999999999)}`
  });
  
  const createRes = http.post(`${BASE_URL}/user`, createPayload, {
    headers: { 'Content-Type': 'application/json' }
  });
  
  check(createRes, {
    'create status 201': (r) => r.status === 201,
  });
  
  if (createRes.status === 201) {
    const userId = createRes.json().id;
    
    // Get user
    const getRes = http.get(`${BASE_URL}/user/${userId}`);
    check(getRes, {
      'get status 200': (r) => r.status === 200,
    });
    
    // Update user
    const updatePayload = JSON.stringify({
      username: `user_${uniqueId}`,
      firstName: `Updated${__VU}`,
      lastName: `Test${__ITER}`,
      email: `updated_${uniqueId}@loadtest.com`,
      phone: `+7${Math.floor(9000000000 + Math.random() * 999999999)}`
    });
    
    const updateRes = http.put(`${BASE_URL}/user/${userId}`, updatePayload, {
      headers: { 'Content-Type': 'application/json' }
    });
    
    check(updateRes, {
      'update status 200': (r) => r.status === 200,
    });
    
    // Delete user
    const deleteRes = http.del(`${BASE_URL}/user/${userId}`);
    check(deleteRes, {
      'delete status 200': (r) => r.status === 200,
    });
  }
  
  sleep(Math.random() * 2);
}