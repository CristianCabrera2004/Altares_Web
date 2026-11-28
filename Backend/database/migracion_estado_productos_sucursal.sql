-- Un estado NULL conserva el estado del catálogo para los productos existentes.
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM information_schema.columns
        WHERE table_schema = 'inventario'
          AND table_name = 'stock_tiendas'
          AND column_name = 'estado'
    ) THEN
        ALTER TABLE inventario.stock_tiendas
            ADD COLUMN IF NOT EXISTS estado VARCHAR(20) CHECK (estado IN ('activo', 'inactivo'));
    END IF;
END;
$$;
