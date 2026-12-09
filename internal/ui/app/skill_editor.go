package app

// newSkillRoute is the skill page's name for a skill being created.
const newSkillRoute = "+new"

const newSkillTemplate = "---\nname: my-skill\ndescription: What the skill does and when to use it, e.g. \"Use when the user asks for a weekly report.\"\n---\n\n" +
	"# My skill\n\nStep-by-step instructions the model follows when it uses this skill.\n"

func skillPageTitle(name string) string {
	if name == newSkillRoute {
		return tr("New skill")
	}
	return name
}
