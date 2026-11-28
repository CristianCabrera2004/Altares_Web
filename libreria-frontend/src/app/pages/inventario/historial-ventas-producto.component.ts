import {
  AfterViewInit, Component, ElementRef, afterRenderEffect, computed, effect,
  inject, input, output, signal, viewChild,
} from '@angular/core';
import { BarController, BarElement, CategoryScale, Chart, LinearScale, Tooltip } from 'chart.js';
import {
  AgrupacionVentasProducto, PeriodoVentasProducto, ReportesService,
} from '../../core/services/reportes.service';

Chart.register(BarController, BarElement, CategoryScale, LinearScale, Tooltip);

@Component({
  selector: 'app-historial-ventas-producto',
  templateUrl: './historial-ventas-producto.component.html',
  styleUrl: './historial-ventas-producto.component.css',
})
export class HistorialVentasProductoComponent implements AfterViewInit {
  private readonly reportes = inject(ReportesService);
  private readonly dialogo = viewChild.required<ElementRef<HTMLDialogElement>>('dialogo');
  private readonly grafica = viewChild<ElementRef<HTMLCanvasElement>>('grafica');
  private readonly fechaActual = new Intl.DateTimeFormat('es-EC', {
    timeZone: 'America/Guayaquil', year: 'numeric', month: 'numeric',
  }).formatToParts();
  private readonly recarga = signal(0);

  readonly producto = input.required<{ id_producto: number; nombre: string }>();
  readonly cerrado = output<void>();
  readonly agrupaciones: { id: AgrupacionVentasProducto; texto: string }[] = [
    { id: 'dia', texto: 'Por día' },
    { id: 'mes', texto: 'Por mes' },
    { id: 'anio', texto: 'Por año' },
  ];
  readonly meses = [
    'Enero', 'Febrero', 'Marzo', 'Abril', 'Mayo', 'Junio',
    'Julio', 'Agosto', 'Septiembre', 'Octubre', 'Noviembre', 'Diciembre',
  ];
  readonly agrupacion = signal<AgrupacionVentasProducto>('dia');
  readonly anio = signal(Number(this.fechaActual.find(parte => parte.type === 'year')!.value));
  readonly mes = signal(Number(this.fechaActual.find(parte => parte.type === 'month')!.value));
  readonly estado = signal<'cargando' | 'listo' | 'error'>('cargando');
  readonly periodos = signal<PeriodoVentasProducto[]>([]);
  readonly resumen = computed(() => this.periodos().reduce(
    (sumas, periodo) => ({
      unidades: sumas.unidades + periodo.unidades,
      ventas: sumas.ventas + periodo.ventas,
      total: sumas.total + periodo.total,
    }),
    { unidades: 0, ventas: 0, total: 0 },
  ));
  readonly numero = new Intl.NumberFormat('es-EC');
  readonly moneda = new Intl.NumberFormat('es-EC', { style: 'currency', currency: 'USD' });

  private readonly filtroAnio = computed(() => String(this.anio()).padStart(4, '0'));
  private readonly filtroMes = computed(() => `${this.filtroAnio()}-${String(this.mes()).padStart(2, '0')}`);
  private readonly fechaConsulta = computed(() => {
    switch (this.agrupacion()) {
      case 'dia': return this.filtroMes();
      case 'mes': return this.filtroAnio();
      case 'anio': return '';
    }
  });

  constructor() {
    effect((onCleanup) => {
      this.recarga();
      const id = this.producto().id_producto;
      const agrupacion = this.agrupacion();
      const fecha = this.fechaConsulta();
      this.estado.set('cargando');
      this.periodos.set([]);

      const consulta = this.reportes.getHistorialProducto(id, agrupacion, fecha).subscribe({
        next: periodos => {
          this.periodos.set(periodos);
          this.estado.set('listo');
        },
        error: () => this.estado.set('error'),
      });
      onCleanup(() => consulta.unsubscribe());
    });

    afterRenderEffect((onCleanup) => {
      const canvas = this.grafica()?.nativeElement;
      if (!canvas) return;

      const puntos = this.puntosGrafica();
      const estilos = getComputedStyle(canvas);
      const texto = estilos.getPropertyValue('--text-muted').trim();
      const borde = estilos.getPropertyValue('--border-subtle').trim();
      const acento = estilos.getPropertyValue('--accent-blue').trim();
      const chart = new Chart(canvas, {
        type: 'bar',
        data: {
          labels: puntos.map(punto => punto.etiqueta),
          datasets: [{
            label: 'Unidades vendidas',
            data: puntos.map(punto => punto.unidades),
            backgroundColor: acento,
            borderRadius: 4,
            maxBarThickness: 44,
          }],
        },
        options: {
          responsive: true,
          maintainAspectRatio: false,
          plugins: { legend: { display: false } },
          scales: {
            x: { grid: { display: false }, ticks: { color: texto, maxRotation: 0 } },
            y: { beginAtZero: true, grid: { color: borde }, ticks: { color: texto, precision: 0 } },
          },
        },
      });
      onCleanup(() => chart.destroy());
    });
  }

  ngAfterViewInit(): void {
    this.dialogo().nativeElement.showModal();
  }

  cerrar(): void {
    this.dialogo().nativeElement.close();
  }

  seleccionarAnio(campo: HTMLInputElement): void {
    if (campo.validity.valid) {
      this.anio.set(campo.valueAsNumber);
    } else {
      campo.value = String(this.anio());
    }
  }

  reintentar(): void {
    this.recarga.update(valor => valor + 1);
  }

  etiquetaPeriodo(fecha: string): string {
    const [anio, mes, dia] = fecha.split('-');
    switch (this.agrupacion()) {
      case 'dia': return `${Number(dia)} de ${this.meses[Number(mes) - 1].toLowerCase()}`;
      case 'mes': return this.meses[Number(mes) - 1];
      case 'anio': return anio;
    }
  }

  private puntosGrafica(): { etiqueta: string; unidades: number }[] {
    const periodos = this.periodos();
    const agrupacion = this.agrupacion();
    if (agrupacion === 'anio') {
      return periodos.map(periodo => ({
        etiqueta: this.etiquetaPeriodo(periodo.fecha),
        unidades: periodo.unidades,
      }));
    }

    const unidadesPorFecha = new Map(periodos.map(periodo => [periodo.fecha, periodo.unidades]));
    if (agrupacion === 'mes') {
      return this.meses.map((mes, indice) => ({
        etiqueta: mes.slice(0, 3),
        unidades: unidadesPorFecha.get(`${this.filtroAnio()}-${String(indice + 1).padStart(2, '0')}-01`) ?? 0,
      }));
    }

    const mes = this.filtroMes();
    const finMes = new Date(`${mes}-01T00:00:00Z`);
    finMes.setUTCMonth(finMes.getUTCMonth() + 1, 0);
    return Array.from({ length: finMes.getUTCDate() }, (_, indice) => ({
      etiqueta: String(indice + 1),
      unidades: unidadesPorFecha.get(`${mes}-${String(indice + 1).padStart(2, '0')}`) ?? 0,
    }));
  }
}
