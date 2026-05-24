import http from 'k6/http';
import { check } from 'k6';
import { Trend } from 'k6/metrics';

// Track latency metric
export const latency = new Trend('request_latency');

// Highest latency seen so far
let maxLatency = 0;

export const options = {
    vus: 100,
    duration: '25s',
};

export default function () {
    // Change the book ID in the URL to test different books
    const res = http.get('http://localhost:8080/api/books/8597e144-1414-49b0-92aa-2aa6baa0b712');

    const currentLatency = res.timings.duration;

    // Record latency
    latency.add(currentLatency);

    check(res, {
        'status is 200': (r) => r.status === 200,
    });

    // Print only if a new max latency is found
    if (currentLatency > maxLatency) {
        maxLatency = currentLatency;

        const timestamp = new Date().toISOString();

        console.log(
            `[${timestamp}] [NEW MAX] ${maxLatency.toFixed(2)} ms | VU=${__VU}`
        );
    }
}