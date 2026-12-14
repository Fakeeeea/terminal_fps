package app

func handlePlay() APP_STATE {
	return APP_RUN
}

func handleEdit() APP_STATE {
	return APP_EDIT
}

func handleQuit() APP_STATE {
	return APP_CLOSE
}

func handleBack() APP_STATE {
	return APP_MENU
}
