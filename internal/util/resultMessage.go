package util

type CommandResultType int

const (
	CommandNotFound = iota
	Normal
	Info
	Warning
	Error
	Successful
)

type ResultMsg struct {
	ResultType CommandResultType
	Output     string
}

func FormatResultMsg(msg ResultMsg) string {
	switch msg.ResultType {
	case CommandNotFound:
		return commandNotFoundStyle.Render("❔ The command " + msg.Output + " does not exist...")
	case Normal:
		return normalStyle.Render("  " + msg.Output)
	case Info:
		return infoStyle.Render("  " + msg.Output)
	case Warning:
		return warningStyle.Render("⚠️ " + msg.Output)
	case Error:
		return ErrorStyle.Render("🛑 " + msg.Output)
	case Successful:
		return sucessfulStyle.Render("✔️ " + msg.Output) //maybe use this one instead ✅?
	default:
		return normalStyle.Render("  " + msg.Output)
	}
}
