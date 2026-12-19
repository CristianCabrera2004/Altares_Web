package handlers

import (
	"database/sql"
	"log"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type ReporteItem struct {
	FechaVenta     string `json:"fecha_venta"`
	IdProducto     int    `json:"id_producto"`
	Producto       string `json:"producto"`
	Categoria      string `json:"categoria"`
	Cantidad       int    `json:"cantidad"`
	PrecioUnitario int    `json:"precio_unitario"`
	Total          int    `json:"total"`
}

// getTiendaIDForReports has been replaced by GetTiendaIDFromCtxOrDb


// ReportesVentasHandler devuelve las ventas en un rango de fechas.
func ReportesVentasHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			json.NewEncoder(w).Encode(map[string]string{"error": "Método no permitido."})
			return
		}

		q := r.URL.Query()
		startDate := q.Get("start_date")
		endDate := q.Get("end_date")
		categoria := q.Get("categoria")
		metodoPago := q.Get("metodo_pago") // "efectivo", "transferencia", o vacío (todos)

		if startDate == "" && endDate == "" {
			hoy := time.Now().In(zonaEcuador)
			endDate = hoy.Format(time.DateOnly)
			startDate = hoy.AddDate(0, -1, 0).Format(time.DateOnly)
		}
		inicio, errInicio := time.Parse(time.DateOnly, startDate)
		fin, errFin := time.Parse(time.DateOnly, endDate)
		if errInicio != nil || errFin != nil || inicio.Year() < 1 || fin.Year() < 1 || inicio.After(fin) {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "Selecciona un rango de fechas válido."})
			return
		}

		idTienda := GetTiendaIDFromCtxOrDb(db, r)

		args := []interface{}{startDate, endDate, idTienda}
		query := `
			SELECT 
				TO_CHAR(v.fecha_venta AT TIME ZONE 'UTC' AT TIME ZONE 'America/Guayaquil', 'YYYY-MM-DD') as fecha_v,
				p.id_producto,
				p.nombre as producto,
				c.nombre as categoria,
				SUM(d.cantidad) as cantidad,
				d.precio_unitario,
				SUM(d.subtotal) as total
			FROM operaciones.detalle_ventas d
			JOIN operaciones.ventas v ON d.id_venta = v.id_venta
			JOIN inventario.productos p ON d.id_producto = p.id_producto
			JOIN inventario.categorias c ON p.id_categoria = c.id_categoria
			WHERE v.fecha_venta >= ($1::date::timestamp AT TIME ZONE 'America/Guayaquil' AT TIME ZONE 'UTC')
			AND v.fecha_venta < (($2::date + 1)::timestamp AT TIME ZONE 'America/Guayaquil' AT TIME ZONE 'UTC')
			AND v.id_tienda = $3
			AND v.estado IN ('completada', 'cerrada')
		`

		if categoria != "" && categoria != "Todas" {
			args = append(args, categoria)
			query += fmt.Sprintf(" AND c.nombre = $%d", len(args))
		}

		if metodoPago == "efectivo" || metodoPago == "transferencia" {
			args = append(args, metodoPago)
			query += fmt.Sprintf(" AND v.metodo_pago = $%d", len(args))
		}

		query += `
			GROUP BY TO_CHAR(v.fecha_venta AT TIME ZONE 'UTC' AT TIME ZONE 'America/Guayaquil', 'YYYY-MM-DD'), p.id_producto, p.nombre, c.nombre, d.precio_unitario
			ORDER BY fecha_v DESC, total DESC
			LIMIT 50000
		`

		rows, err := db.Query(query, args...)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": "Error al generar el reporte de ventas."})
			return
		}
		defer rows.Close()

		var items = []ReporteItem{}
		for rows.Next() {
			var i ReporteItem
			if err := rows.Scan(&i.FechaVenta, &i.IdProducto, &i.Producto, &i.Categoria, &i.Cantidad, &i.PrecioUnitario, &i.Total); err != nil {
				continue
			}
			items = append(items, i)
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(items)
	}
}

type GraficaData struct {
	Fecha              string `json:"fecha"`
	Total              int    `json:"total"` // en centavos
	TotalEfectivo      int    `json:"total_efectivo"`
	TotalTransferencia int    `json:"total_transferencia"`
}

// ReporteGraficaHandler devuelve las ventas totales agrupadas por día.
func ReporteGraficaHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			json.NewEncoder(w).Encode(map[string]string{"error": "Método no permitido."})
			return
		}

		periodo := r.URL.Query().Get("periodo")
		idTienda := GetTiendaIDFromCtxOrDb(db, r)

		var selectClause string
		var groupClause string
		var whereClause string

		switch periodo {
		case "7":
			whereClause = "AND fecha_venta AT TIME ZONE 'UTC' AT TIME ZONE 'America/Guayaquil' >= (CURRENT_TIMESTAMP AT TIME ZONE 'America/Guayaquil')::date - INTERVAL '6 days'"
			selectClause = "TO_CHAR(fecha_venta AT TIME ZONE 'UTC' AT TIME ZONE 'America/Guayaquil', 'YYYY-MM-DD') as fecha"
			groupClause = "TO_CHAR(fecha_venta AT TIME ZONE 'UTC' AT TIME ZONE 'America/Guayaquil', 'YYYY-MM-DD')"
		case "30":
			whereClause = "AND fecha_venta AT TIME ZONE 'UTC' AT TIME ZONE 'America/Guayaquil' >= (CURRENT_TIMESTAMP AT TIME ZONE 'America/Guayaquil')::date - INTERVAL '11 months'"
			selectClause = "TO_CHAR(fecha_venta AT TIME ZONE 'UTC' AT TIME ZONE 'America/Guayaquil', 'YYYY-MM') as fecha"
			groupClause = "TO_CHAR(fecha_venta AT TIME ZONE 'UTC' AT TIME ZONE 'America/Guayaquil', 'YYYY-MM')"
		case "365":
			whereClause = "AND fecha_venta AT TIME ZONE 'UTC' AT TIME ZONE 'America/Guayaquil' >= (CURRENT_TIMESTAMP AT TIME ZONE 'America/Guayaquil')::date - INTERVAL '4 years'"
			selectClause = "TO_CHAR(fecha_venta AT TIME ZONE 'UTC' AT TIME ZONE 'America/Guayaquil', 'YYYY') as fecha"
			groupClause = "TO_CHAR(fecha_venta AT TIME ZONE 'UTC' AT TIME ZONE 'America/Guayaquil', 'YYYY')"
		case "0":
			whereClause = ""
			selectClause = "TO_CHAR(fecha_venta AT TIME ZONE 'UTC' AT TIME ZONE 'America/Guayaquil', 'YYYY') as fecha"
			groupClause = "TO_CHAR(fecha_venta AT TIME ZONE 'UTC' AT TIME ZONE 'America/Guayaquil', 'YYYY')"
		default:
			whereClause = "AND fecha_venta AT TIME ZONE 'UTC' AT TIME ZONE 'America/Guayaquil' >= (CURRENT_TIMESTAMP AT TIME ZONE 'America/Guayaquil')::date - INTERVAL '14 days'"
			selectClause = "TO_CHAR(fecha_venta AT TIME ZONE 'UTC' AT TIME ZONE 'America/Guayaquil', 'YYYY-MM-DD') as fecha"
			groupClause = "TO_CHAR(fecha_venta AT TIME ZONE 'UTC' AT TIME ZONE 'America/Guayaquil', 'YYYY-MM-DD')"
		}

		// Construir cláusulas equivalentes para devoluciones reemplazando 'fecha_venta' por 'd.fecha_devolucion'
		devSelectClause := selectClause
		devGroupClause := groupClause
		devWhereClause := whereClause
		// Reemplazos simples:
		devSelectClause = strings.ReplaceAll(devSelectClause, "fecha_venta", "d.fecha_devolucion")
		devGroupClause = strings.ReplaceAll(devGroupClause, "fecha_venta", "d.fecha_devolucion")
		devWhereClause = strings.ReplaceAll(devWhereClause, "fecha_venta", "d.fecha_devolucion")

		query := fmt.Sprintf(`
			WITH ventas_diarias AS (
				SELECT 
					%s,
					SUM(total) as total_ventas,
					SUM(CASE WHEN metodo_pago = 'efectivo' THEN total ELSE 0 END) as ventas_efectivo,
					SUM(CASE WHEN metodo_pago = 'transferencia' THEN total ELSE 0 END) as ventas_transferencia
				FROM operaciones.ventas
				LEFT JOIN operaciones.facturas f ON operaciones.ventas.id_venta = f.id_venta
				WHERE estado IN ('completada', 'cerrada') AND id_tienda = $1
				  AND (f.id_factura IS NULL OR (f.cliente_identificacion = '9999999999999' AND f.cliente_nombre = 'Consumidor Final'))
				  %s
				GROUP BY %s
			),
			devoluciones_diarias AS (
				SELECT 
					%s,
					SUM(d.cantidad_devuelta * p.precio_venta) as total_devoluciones,
					SUM(CASE WHEN v.metodo_pago = 'efectivo' THEN d.cantidad_devuelta * p.precio_venta ELSE 0 END) as devoluciones_efectivo,
					SUM(CASE WHEN v.metodo_pago = 'transferencia' THEN d.cantidad_devuelta * p.precio_venta ELSE 0 END) as devoluciones_transferencia
				FROM operaciones.devoluciones d
				JOIN inventario.productos p ON d.id_producto = p.id_producto
				LEFT JOIN operaciones.ventas v ON d.id_venta = v.id_venta
				LEFT JOIN operaciones.facturas f ON v.id_venta = f.id_venta
				WHERE d.id_tienda = $1
				  AND (f.id_factura IS NULL OR (f.cliente_identificacion = '9999999999999' AND f.cliente_nombre = 'Consumidor Final'))
				  %s
				GROUP BY %s
			)
			SELECT 
				v.fecha,
				(v.total_ventas - COALESCE(d.total_devoluciones, 0)) as total,
				(v.ventas_efectivo - COALESCE(d.devoluciones_efectivo, 0)) as total_efectivo,
				(v.ventas_transferencia - COALESCE(d.devoluciones_transferencia, 0)) as total_transferencia
			FROM ventas_diarias v
			LEFT JOIN devoluciones_diarias d ON v.fecha = d.fecha
			ORDER BY v.fecha ASC
		`, selectClause, whereClause, groupClause, devSelectClause, devWhereClause, devGroupClause)

		rows, err := db.Query(query, idTienda)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": "Error al consultar datos de la gráfica."})
			return
		}
		defer rows.Close()

		var data []GraficaData
		for rows.Next() {
			var g GraficaData
			if err := rows.Scan(&g.Fecha, &g.Total, &g.TotalEfectivo, &g.TotalTransferencia); err != nil {
				continue
			}
			data = append(data, g)
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(data)
	}
}

// FacturaDiariaConsumidorFinalHandler aggregates all sales for "Consumidor Final" on a given day.
func FacturaDiariaConsumidorFinalHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			json.NewEncoder(w).Encode(map[string]string{"error": "Método no permitido."})
			return
		}

		q := r.URL.Query()
		fechaStr := q.Get("fecha") // Formato YYYY-MM-DD
		metodoPagoStr := q.Get("metodo_pago")
		if fechaStr == "" {
			fechaStr = time.Now().In(zonaEcuador).Format(time.DateOnly)
		}
		fecha, errFecha := time.Parse(time.DateOnly, fechaStr)
		if errFecha != nil || fecha.Year() < 1 {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "Selecciona una fecha válida."})
			return
		}

		idTienda := GetTiendaIDFromCtxOrDb(db, r)

		// Agrupar los detalles de ventas del día actual para consumidor final
		query := `
			WITH ventas_del_dia AS (
				SELECT 
					p.id_producto,
					p.nombre, 
					SUM(d.cantidad) as total_cantidad, 
					d.precio_unitario, 
					COALESCE(d.iva_aplicado, 0) as iva_aplicado, 
					SUM(d.subtotal) as total_subtotal
				FROM operaciones.detalle_ventas d
				JOIN operaciones.ventas v ON d.id_venta = v.id_venta
				LEFT JOIN operaciones.facturas f ON f.id_venta = v.id_venta
				JOIN inventario.productos p ON d.id_producto = p.id_producto
				WHERE v.id_tienda = $1 
				  AND DATE(v.fecha_venta AT TIME ZONE 'UTC' AT TIME ZONE 'America/Guayaquil') = $2
				  AND ($3::text = '' OR v.metodo_pago = $3::text)
				  AND v.estado IN ('completada', 'cerrada')
				  AND (f.id_factura IS NULL OR (f.cliente_identificacion = '9999999999999' AND f.cliente_nombre = 'Consumidor Final'))
				GROUP BY p.id_producto, p.nombre, d.precio_unitario, COALESCE(d.iva_aplicado, 0)
			),
			devoluciones_del_dia AS (
				SELECT
					dev.id_producto,
					SUM(dev.cantidad_devuelta) as total_devuelta,
					SUM(dev.cantidad_devuelta * p.precio_venta) as total_dinero_devuelto
				FROM operaciones.devoluciones dev
				JOIN inventario.productos p ON dev.id_producto = p.id_producto
				LEFT JOIN operaciones.ventas v ON dev.id_venta = v.id_venta
				LEFT JOIN operaciones.facturas f ON f.id_venta = v.id_venta
				WHERE dev.id_tienda = $1 AND DATE(dev.fecha_devolucion AT TIME ZONE 'UTC' AT TIME ZONE 'America/Guayaquil') = $2 
				  AND ($3::text = '' OR v.metodo_pago = $3::text)
				  AND (f.id_factura IS NULL OR (f.cliente_identificacion = '9999999999999' AND f.cliente_nombre = 'Consumidor Final'))
				GROUP BY dev.id_producto
			)
			SELECT 
				COALESCE(vd.nombre, p.nombre) as nombre,
				COALESCE(vd.total_cantidad, 0) - COALESCE(dd.total_devuelta, 0) as cantidad,
				COALESCE(vd.precio_unitario, p.precio_venta) as precio_unitario,
				COALESCE(vd.iva_aplicado, 0) as iva_aplicado,
				COALESCE(vd.total_subtotal, 0) - COALESCE(dd.total_dinero_devuelto, 0) as subtotal
			FROM ventas_del_dia vd
			FULL OUTER JOIN devoluciones_del_dia dd ON vd.id_producto = dd.id_producto
			LEFT JOIN inventario.productos p ON p.id_producto = COALESCE(vd.id_producto, dd.id_producto)
			WHERE (COALESCE(vd.total_cantidad, 0) - COALESCE(dd.total_devuelta, 0)) > 0
			ORDER BY nombre ASC
		`

		rows, err := db.Query(query, idTienda, fechaStr, metodoPagoStr)
		if err != nil {
			log.Printf("ERROR factura-diaria: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": fmt.Sprintf("Error SQL: %v", err)})
			return
		}
		defer rows.Close()

		var items []InvoiceDetail
		for rows.Next() {
			var item InvoiceDetail
			if err := rows.Scan(&item.Producto, &item.Cantidad, &item.PrecioUnitario, &item.IvaAplicado, &item.Subtotal); err == nil {
				items = append(items, item)
			}
		}

		var f FacturaResponse
		f.IdVenta = 0
		f.NombreTipoFactura = "Factura Global Diaria"
		f.ClienteIdentificacion = "9999999999999"
		f.ClienteNombre = "Consumidor Final"
		f.FechaEmision = time.Now().In(zonaEcuador).Format("2006-01-02 15:04:05")
		
		var subtotal, totalIva, total int
		for _, item := range items {
			f.Items = append(f.Items, item)
			
			lineTotal := item.Subtotal
			lineBase := lineTotal
			ivaLinea := 0
			if item.IvaAplicado > 0 {
				lineBase = int(float64(lineTotal) / (1.0 + float64(item.IvaAplicado)/100.0))
				ivaLinea = lineTotal - lineBase
			}
			subtotal += lineBase
			totalIva += ivaLinea
			total += lineTotal
		}
		f.Subtotal = subtotal
		f.TotalIva = totalIva
		f.Total = total

		if f.Items == nil {
			f.Items = make([]InvoiceDetail, 0)
		}

		// Segunda consulta para calcular los totales por método de pago
		queryTotals := `
			WITH ventas_del_dia AS (
				SELECT v.metodo_pago, SUM(d.subtotal) as total_subtotal
				FROM operaciones.detalle_ventas d
				JOIN operaciones.ventas v ON d.id_venta = v.id_venta
				LEFT JOIN operaciones.facturas f ON f.id_venta = v.id_venta
				WHERE v.id_tienda = $1 
				  AND DATE(v.fecha_venta AT TIME ZONE 'UTC' AT TIME ZONE 'America/Guayaquil') = $2
				  AND ($3::text = '' OR v.metodo_pago = $3::text)
				  AND v.estado IN ('completada', 'cerrada')
				  AND (f.id_factura IS NULL OR (f.cliente_identificacion = '9999999999999' AND f.cliente_nombre = 'Consumidor Final'))
				GROUP BY v.metodo_pago
			),
			devoluciones_del_dia AS (
				SELECT v.metodo_pago, SUM(dev.cantidad_devuelta * p.precio_venta) as total_dinero_devuelto
				FROM operaciones.devoluciones dev
				JOIN inventario.productos p ON dev.id_producto = p.id_producto
				LEFT JOIN operaciones.ventas v ON dev.id_venta = v.id_venta
				LEFT JOIN operaciones.facturas f ON f.id_venta = v.id_venta
				WHERE dev.id_tienda = $1 AND DATE(dev.fecha_devolucion AT TIME ZONE 'UTC' AT TIME ZONE 'America/Guayaquil') = $2
				  AND ($3::text = '' OR v.metodo_pago = $3::text)
				  AND (f.id_factura IS NULL OR (f.cliente_identificacion = '9999999999999' AND f.cliente_nombre = 'Consumidor Final'))
				GROUP BY v.metodo_pago
			)
			SELECT 
				COALESCE(vd.metodo_pago, dd.metodo_pago) as metodo_pago,
				COALESCE(vd.total_subtotal, 0) - COALESCE(dd.total_dinero_devuelto, 0) as subtotal
			FROM ventas_del_dia vd
			FULL OUTER JOIN devoluciones_del_dia dd ON vd.metodo_pago = dd.metodo_pago
		`
		rowsTotals, errTotals := db.Query(queryTotals, idTienda, fechaStr, metodoPagoStr)
		if errTotals == nil {
			defer rowsTotals.Close()
			for rowsTotals.Next() {
				var metodo string
				var sub int
				if err := rowsTotals.Scan(&metodo, &sub); err == nil {
					metodoLower := strings.ToLower(strings.TrimSpace(metodo))
					if metodoLower == "efectivo" {
						f.TotalEfectivo += sub
					} else if metodoLower == "transferencia" {
						f.TotalTransferencia += sub
					}
				}
			}
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(f)
	}
}
