
import { CommonModule } from '@angular/common';
import { ChangeDetectorRef, Component, OnDestroy, OnInit } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { interval, Subscription } from 'rxjs';
import { Product } from './core/models/product';
import { Invoice, InvoiceService } from './core/services/invoice.service';
import { ProductService } from './core/services/product.service';

@Component({
  selector: 'app-root',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './app.component.html'
})
export class AppComponent implements OnInit, OnDestroy {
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
  };
  invoiceItemsDraft: { product_code: string; quantity: number }[] = [];
  private refreshSub?: Subscription;

  constructor(
    private productService: ProductService,
    private invoiceService: InvoiceService,
    private cdr: ChangeDetectorRef
  ) {}

  ngOnInit(): void {
    this.loadProducts();
    this.loadInvoices();
    this.refreshSub = interval(3000).subscribe(() => {
      this.loadProducts(false);
      this.loadInvoices(false);
    });
  }

  ngOnDestroy(): void {
    this.refreshSub?.unsubscribe();
  }

  loadInvoices(showError = true): void {
    this.invoiceService.list().subscribe({
      next: (data) => {
        this.invoices = data;
        this.cdr.detectChanges();
      },
      error: () => {
        if (showError) {
          this.invoiceError = 'Erro ao carregar notas';
        }
      }
    });
  }

  loadProducts(showError = true): void {
    this.loading = true;
    if (showError) {
      this.error = '';
    }
    this.productService.list().subscribe({
      next: (data) => {
        this.products = data;
        this.loading = false;
        this.cdr.detectChanges();
      },
      error: () => {
        if (showError) {
          this.error = 'Erro ao carregar produtos';
        }
        this.loading = false;
      }
    });
  }

  save(): void {
    this.error = '';
    if (!this.form.code || !this.form.description || this.form.balance < 0) {
      this.error = 'Preencha código, descrição e valor (>= 0)';
      return;
    }

    this.productService.create(this.form).subscribe({
      next: (created) => {
        this.products = [created, ...this.products];
        this.form = { code: '', description: '', balance: 0 };
        this.cdr.detectChanges();
      },
      error: () => (this.error = 'Erro ao cadastrar produto')
    });
  }

  addInvoiceItem(): void {
    if (!this.invoiceForm.product_code || this.invoiceForm.quantity <= 0) {
      this.invoiceError = 'Informe código produto e quantidade > 0';
      return;
    }

    this.invoiceItemsDraft = [
      ...this.invoiceItemsDraft,
      {
        product_code: this.invoiceForm.product_code,
        quantity: this.invoiceForm.quantity
      }
    ];
    this.invoiceForm = { product_code: '', quantity: 1 };
    this.invoiceError = '';
    this.cdr.detectChanges();
  }

  removeInvoiceItem(index: number): void {
    this.invoiceItemsDraft = this.invoiceItemsDraft.filter((_, i) => i !== index);
    this.cdr.detectChanges();
  }

  createInvoice(): void {
    this.invoiceError = '';
    if (this.invoiceItemsDraft.length === 0) {
      this.invoiceError = 'Adicione ao menos 1 item na nota';
      return;
    }

    this.invoiceService.create({
      items: this.invoiceItemsDraft
    }).subscribe({
      next: (createdInvoice) => {
        this.invoices = [createdInvoice, ...this.invoices];
        this.invoiceItemsDraft = [];
        this.invoiceForm = { product_code: '', quantity: 1 };
        this.cdr.detectChanges();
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
            this.loadProducts(false);
            this.printingId = null;
            this.cdr.detectChanges();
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