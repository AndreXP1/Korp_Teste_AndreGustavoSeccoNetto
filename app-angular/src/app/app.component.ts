
import { CommonModule } from '@angular/common';
import { Component, OnInit } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { Product } from './core/models/product';
import { Invoice, InvoiceService } from './core/services/invoice.service';
import { ProductService } from './core/services/product.service';

@Component({
  selector: 'app-root',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './app.component.html'
})
export class AppComponent implements OnInit {
  products: Product[] = [];
  loading = false;
  error = '';

  form = {
    code: '',
    description: '',
    balance: 0
  };

  invoices: Invoice[] = [];
  invoiceError = '';
  printingId: number | null = null;

  invoiceForm = {
    product_code: '',
    quantity: 1
  }

  constructor(
    private productService: ProductService,
    private invoiceService: InvoiceService
  ) {}

  ngOnInit(): void {
    this.loadProducts();
    this.loadInvoices();
  }

  loadInvoices(): void {
    this.invoiceService.list().subscribe({
      next: (data) => this.invoices = data,
      error: () => this.invoiceError = 'Erro ao carregar notas'
    });
  }

  loadProducts(): void {
    this.loading = true;
    this.error = '';
    this.productService.list().subscribe({
      next: (data) => {
        this.products = data;
        this.loading = false;
      },
      error: () => {
        this.error = 'Erro ao carregar produtos';
        this.loading = false;
      }
    });
  }

  save(): void {
    this.error = '';
    if (!this.form.code || !this.form.description || this.form.balance < 0) {
      this.error = 'Preencha code, description e balance (>= 0)';
      return;
    }

    this.productService.create(this.form).subscribe({
      next: () => {
        this.form = { code: '', description: '', balance: 0 };
        this.loadProducts();
      },
      error: () => (this.error = 'Erro ao cadastrar produto')
    });
  }


  createInvoice(): void {
  this.invoiceError = '';
  if (!this.invoiceForm.product_code || this.invoiceForm.quantity <= 0) {
    this.invoiceError = 'Informe product_code e quantity > 0';
    return;
  }

  this.invoiceService.create({
    items: [{ product_code: this.invoiceForm.product_code, quantity: this.invoiceForm.quantity }]
  }).subscribe({
    next: () => {
      this.invoiceForm = { product_code: '', quantity: 1 };
      this.loadInvoices();
    },
    error: () => this.invoiceError = 'Erro ao criar nota'
  });
}

printInvoice(invoice: Invoice): void {
  this.invoiceError = '';
  this.printingId = invoice.id;

  this.invoiceService.print(invoice.id).subscribe({
    next: () => {
      this.invoiceService.getById(invoice.id).subscribe({
        next: (updated) => {
          this.invoices = this.invoices.map(i => i.id === updated.id ? updated : i);
          this.loadProducts(); // atualiza saldo em tela
          this.printingId = null;
        },
        error: () => {
          this.invoiceError = 'Impressa, mas falhou ao recarregar nota';
          this.printingId = null;
        }
      });
    },
    error: (err) => {
      this.invoiceError = err?.error?.error || 'Erro ao imprimir nota';
      this.printingId = null;
    }
  });
}

}