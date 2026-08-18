import { HttpClient } from '@angular/common/http';
import { Injectable } from '@angular/core';
import { Observable } from 'rxjs';

export interface InvoiceItem {
    id: number;
    invoice_id: number;
    product_code: string;
    quantity: number;
    created_at: string;
}

export interface Invoice {
    id: number;
    number: number;
    status: 'OPEN' | 'CLOSED';
    created_at: string;
    updated_at: string;
    closed_at?: string | null;
    items: InvoiceItem[];
}

@Injectable({ providedIn: 'root' })
export class InvoiceService {
private baseUrl = '/billing/invoices';

constructor(private http: HttpClient) {}

create(payload: { items: { product_code: string; quantity: number }[] }): Observable<Invoice> {
    return this.http.post<Invoice>(this.baseUrl, payload);
}

getById(id: number): Observable<Invoice> {
    return this.http.get<Invoice>(`${this.baseUrl}/${id}`);
}

print(id: number): Observable<{ message: string; status: string }> {
    return this.http.post<{ message: string; status: string }>(`${this.baseUrl}/${id}/print`, {});
}

list(): Observable<Invoice[]> {
    return this.http.get<Invoice[]>(`${this.baseUrl}`);
}
}