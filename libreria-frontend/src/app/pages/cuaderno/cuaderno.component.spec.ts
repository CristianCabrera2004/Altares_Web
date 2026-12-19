import { Component, input, output } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { of } from 'rxjs';
import { AuthService } from '../../core/services/auth.service';
import { CuadernoService, ProductoCatalogo } from '../../core/services/cuaderno.service';
import { PdfService } from '../../core/services/pdf.service';
import { ScannerComponent } from '../../shared/components/scanner/scanner.component';
import { CuadernoComponent } from './cuaderno.component';

@Component({ selector: 'app-scanner', template: '' })
class ScannerPrueba {
  visible = input(false);
  close = output<void>();
  scanSuccess = output<string>();
}

describe('CuadernoComponent', () => {
  it('permite ajustar un producto duplicado antes de modificar la factura', () => {
    const producto: ProductoCatalogo = {
      id_producto: 1, nombre: 'Cuaderno universitario de cuadros', id_categoria: 1,
      nombre_categoria: 'Papelería', tasa_iva: 0, tipo_iva: 'sin_iva', stock_actual: 3,
      stock_alerta_min: 1, precio_venta: 100, estado: 'activo'
    };
    TestBed.configureTestingModule({
      imports: [CuadernoComponent],
      providers: [
        { provide: CuadernoService, useValue: { getProductosActivos: () => of([producto]) } },
        { provide: AuthService, useValue: {} },
        { provide: PdfService, useValue: {} }
      ]
    }).overrideComponent(CuadernoComponent, {
      remove: { imports: [ScannerComponent] },
      add: { imports: [ScannerPrueba] }
    });
    const fixture = TestBed.createComponent(CuadernoComponent);
    fixture.detectChanges();

    const componente = fixture.componentInstance;
    const dialogo = fixture.nativeElement.querySelector('dialog') as HTMLDialogElement;
    dialogo.showModal = () => dialogo.setAttribute('open', '');
    dialogo.close = () => {
      dialogo.removeAttribute('open');
      dialogo.dispatchEvent(new Event('close'));
    };

    componente.agregarItem(producto);
    componente.agregarItem(producto);
    fixture.detectChanges();
    expect(dialogo.open).toBe(true);
    expect(dialogo.textContent).toContain(producto.nombre);
    expect(componente.items()[0].cantidad).toBe(1);

    componente.ajustarCantidadEditada(1);
    componente.guardarCantidadEditada();
    expect(componente.items()).toHaveLength(1);
    expect(componente.items()[0].cantidad).toBe(2);

    componente.agregarItem(producto);
    componente.ajustarCantidadEditada(-1);
    componente.cerrarEditorCantidad();
    expect(componente.items()[0].cantidad).toBe(2);

    componente.agregarItem(producto);
    componente.ajustarCantidadEditada(-1);
    componente.guardarCantidadEditada();
    expect(componente.items()[0].cantidad).toBe(1);
  });
});
