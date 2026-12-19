import { ComponentFixture, TestBed } from '@angular/core/testing';
import { of, Subject } from 'rxjs';
import { PdfService } from '../../core/services/pdf.service';
import { ReporteItem, ReportesService } from '../../core/services/reportes.service';
import { esFechaCalendario, fechaEcuador } from '../../core/utils/fecha-ecuador';
import { ReportesComponent } from './reportes.component';

describe('ReportesComponent', () => {
  let fixture: ComponentFixture<ReportesComponent>;
  const getVentas = vi.fn();

  beforeEach(() => {
    getVentas.mockReset().mockReturnValue(of([]));
    TestBed.configureTestingModule({
      imports: [ReportesComponent],
      providers: [
        { provide: PdfService, useValue: {} },
        { provide: ReportesService, useValue: {
          getVentas,
          getFacturas: () => of([]),
          getFacturaDiaria: () => of({})
        } }
      ]
    });
    fixture = TestBed.createComponent(ReportesComponent);
    fixture.detectChanges();
    fixture.componentInstance.setTab('ventas');
    fixture.detectChanges();
    getVentas.mockClear();
  });

  afterEach(() => {
    fixture.destroy();
    vi.useRealTimers();
  });

  function escribirFecha(id: string, valor: string): void {
    const input = fixture.nativeElement.querySelector(id) as HTMLInputElement;
    input.value = valor;
    input.dispatchEvent(new Event('input', { bubbles: true }));
    fixture.detectChanges();
  }

  it('consulta el rango final escrito manualmente y descarta respuestas anteriores', () => {
    vi.useFakeTimers();
    const anterior = new Subject<ReporteItem[]>();
    getVentas.mockReturnValueOnce(anterior);
    fixture.componentInstance.generarReporte();
    getVentas.mockClear();

    escribirFecha('#fechaInicio', '');
    escribirFecha('#fechaInicio', '0020-12-18');
    escribirFecha('#fechaInicio', '2026-12-18');
    escribirFecha('#fechaFin', '2026-12-18');

    const venta: ReporteItem = { fecha_venta: '2026-12-18', id_producto: 1, producto: 'Cuaderno', categoria: 'Papelería', cantidad: 2, precio_unitario: 100, total: 200 };
    anterior.next([venta]);
    expect(fixture.componentInstance.items()).toEqual([]);
    expect(getVentas).not.toHaveBeenCalled();

    getVentas.mockReturnValue(of([venta]));
    vi.advanceTimersByTime(350);
    expect(getVentas).toHaveBeenCalledExactlyOnceWith('2026-12-18', '2026-12-18', 'Todas', 'Todos');
    expect(fixture.componentInstance.items()).toEqual([venta]);
  });

  it('rechaza un rango invertido y una fecha incompleta', () => {
    vi.useFakeTimers();
    escribirFecha('#fechaInicio', '2026-12-19');
    escribirFecha('#fechaFin', '2026-12-18');
    vi.advanceTimersByTime(350);
    expect(getVentas).not.toHaveBeenCalled();
    expect(fixture.componentInstance.errorMsg()).toContain('rango');
    escribirFecha('#fechaInicio', '');
    vi.advanceTimersByTime(350);
    expect(getVentas).not.toHaveBeenCalled();
  });
});

describe('Fechas de Ecuador', () => {
  it('mantiene el día hasta las 23:59:59 de Ecuador', () => {
    expect(fechaEcuador(new Date('2026-12-19T00:00:00Z'))).toBe('2026-12-18');
    expect(fechaEcuador(new Date('2026-12-19T04:59:59Z'))).toBe('2026-12-18');
    expect(fechaEcuador(new Date('2026-12-19T05:00:00Z'))).toBe('2026-12-19');
  });

  it('valida fechas completas del calendario', () => {
    expect(esFechaCalendario('2024-02-29')).toBe(true);
    expect(esFechaCalendario('2026-02-29')).toBe(false);
    expect(esFechaCalendario('20265-12-18')).toBe(false);
    expect(esFechaCalendario('0000-12-18')).toBe(false);
  });
});
