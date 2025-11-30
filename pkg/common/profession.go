package common

// Définir les professions
type Profession string

// GetProfessionBuildingMap retourne l'association entre une profession et le type de bâtiment correspondant.
func GetProfessionBuildingMap() map[Profession]BuildingType {
	return map[Profession]BuildingType{
		ProfessionTeacher:  SchoolBuild,
		ProfessionDoctor:   HospitalBuild,
		ProfessionWorker:   FactoryBuild,
		ProfessionResident: HomeBuild,
	}
}
