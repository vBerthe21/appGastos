package service

import "context"

type Grupo struct {
	ID            int32
	Nombre        string
	GastadoMes    float64
	AporteUsuario float64
}

type Aporte struct {
	Dni        int32
	Nombre     string
	Apellido   string
	GastadoMes float64
}

func (s *Service) ListarGrupos(ctx context.Context, dni int32) ([]Grupo, error) {
	filas, err := s.q.ListarGruposDeUsuario(ctx, dni)
	if err != nil {
		return nil, err
	}

	var grupos []Grupo
	for _, f := range filas {
		gastado, err := f.GastadoMes.Float64Value()
		if err != nil {
			return nil, err
		}
		aporte, err := f.AporteUsuario.Float64Value()
		if err != nil {
			return nil, err
		}
		grupos = append(grupos, Grupo{
			ID:            f.ID,
			Nombre:        f.Nombre,
			GastadoMes:    gastado.Float64,
			AporteUsuario: aporte.Float64,
		})
	}
	return grupos, nil
}

func (s *Service) ListarAportes(ctx context.Context, idGrupo int32) ([]Aporte, error) {
	filas, err := s.q.ListarAportesDeGrupo(ctx, idGrupo)
	if err != nil {
		return nil, err
	}
	var aportes []Aporte
	for _, f := range filas {
		gastado, err := f.GastadoMes.Float64Value()
		if err != nil {
			return nil, err
		}
		aportes = append(aportes, Aporte{
			Dni:        f.Dni,
			Nombre:     f.Nombre,
			Apellido:   f.Apellido,
			GastadoMes: gastado.Float64,
		})
	}
	return aportes, nil
}
