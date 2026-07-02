import http from 'k6/http';
import { sleep } from 'k6';

export const options = {
  vus: 50,          // 50 virtual users
  duration: '10s',  // 10 seconds
};

export default function () {
  http.get('http://localhost:8080');
  sleep(0.1);
}