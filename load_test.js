import http from 'k6/http';
import { check } from 'k6';

export let options = {
    stages: [
        { duration: '5s', target: 500 },  
        { duration: '10s', target: 1000 },  
        { duration: '5s', target: 4000 },  
        { duration: '5s', target: 10000 }, 
        { duration: '8s', target: 0 },   
    ],
};

export default function () {
    const payload = JSON.stringify([
        { name: 'Laptop', price: 1200, discount: 10 },
        { name: 'Phone', price: 800, discount: 5 },
        { name: 'Headphones', price: 200, discount: 20 }
    ]);

    const params = {
        headers: { 'Content-Type': 'application/json' },
    };

    let res = http.post('http://localhost:8080/calculate', payload, params);
    check(res, {
        'status is 200': (r) => r.status === 200,
        'returned array length 3': (r) => JSON.parse(r.body).length === 3,
    });
}
