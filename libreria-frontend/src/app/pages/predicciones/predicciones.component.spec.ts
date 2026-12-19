import { TestBed } from '@angular/core/testing';
import { of } from 'rxjs';
import { AuthService } from '../../core/services/auth.service';
import { PredictionService, Prediccion } from '../../core/services/prediction.service';
import { PrediccionesComponent } from './predicciones.component';

describe('PrediccionesComponent', () => {
  it('muestra las categorías del catálogo y filtra por su identificador', async () => {
    const prediccion: Prediccion = {
      id_producto: 10, nombre: 'Cuaderno', id_categoria: 1, nombre_categoria: 'Papelería',
      cantidad_proyectada: 5, margen_error: 0.1, stock_actual: 1, stock_alerta_min: 2,
      cantidad_a_comprar: 4
    };
    TestBed.configureTestingModule({
      imports: [PrediccionesComponent],
      providers: [
        { provide: AuthService, useValue: { getNombreTienda: () => 'Tienda' } },
        { provide: PredictionService, useValue: {
          getCategorias: () => of([{ id_categoria: 1, nombre: 'Papelería' }, { id_categoria: 2, nombre: 'Bazar' }]),
          getPredicciones: () => of({ dias_con_datos: 30, predicciones: [prediccion] })
        } }
      ]
    });
    const fixture = TestBed.createComponent(PrediccionesComponent);
    fixture.detectChanges();
    await fixture.whenStable();

    const select = fixture.nativeElement.querySelector('select[aria-label="Categoría"]') as HTMLSelectElement;
    expect(Array.from(select.options, option => option.textContent?.trim())).toEqual(['Todas las categorías', 'Bazar', 'Papelería']);
    select.selectedIndex = 1;
    select.dispatchEvent(new Event('change'));
    fixture.detectChanges();
    expect(fixture.componentInstance.filtered()).toEqual([]);
    expect(fixture.componentInstance.listaCompras()).toEqual([]);

    select.selectedIndex = 2;
    select.dispatchEvent(new Event('change'));
    fixture.detectChanges();
    expect(fixture.componentInstance.filtered()).toEqual([prediccion]);
    expect(fixture.componentInstance.listaCompras()).toEqual([prediccion]);

    fixture.componentInstance.advertencia.set('Historial de ventas insuficiente');
    fixture.detectChanges();
    expect(fixture.nativeElement.querySelector('select[aria-label="Categoría"]')).toBeTruthy();
  });
});
