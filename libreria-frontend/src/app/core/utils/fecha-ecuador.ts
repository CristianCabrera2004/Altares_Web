export const ZONA_HORARIA_ECUADOR = 'America/Guayaquil';

const formatoFecha = new Intl.DateTimeFormat('es-EC', {
  timeZone: ZONA_HORARIA_ECUADOR,
  year: 'numeric',
  month: '2-digit',
  day: '2-digit'
});

/** Fecha de calendario de Ecuador continental para filtros y campos de tipo date. */
export function fechaEcuador(instante = new Date()): string {
  const partes = formatoFecha.formatToParts(instante);
  const anio = partes.find(p => p.type === 'year')!.value;
  const mes = partes.find(p => p.type === 'month')!.value;
  const dia = partes.find(p => p.type === 'day')!.value;
  return `${anio}-${mes}-${dia}`;
}

/** Comprueba una fecha de calendario completa en el formato de los campos date. */
export function esFechaCalendario(fecha: string): boolean {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(fecha) || fecha.startsWith('0000-')) return false;
  const calendario = new Date(`${fecha}T00:00:00Z`);
  return Number.isFinite(calendario.getTime()) && calendario.toISOString().slice(0, 10) === fecha;
}
