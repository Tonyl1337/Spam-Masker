package spammask

func maskSpam(s string) string {
	
	buf := []byte(s)
	
	i := 0;
	for i < len(buf){

		if i+7 <= len(buf) &&
		buf[i] == 'h' &&
		buf[i+1] == 't' &&
		buf[i+2] == 't' &&
		buf[i+3] == 'p' &&
		buf[i+4] == ':' &&
		buf[i+5] == '/' &&
		buf[i+6] == '/'  	{

			end := i + 7
			for end < len(buf) && buf[end] != ' ' && buf[end] != '\t' && buf[end] != '\n' {
				end++
			}
			for j := i + 7; j < end; j++{
				buf[j] = '*'
			}
			i = end
			}	else {
			i++
		  }

		}
		return string(buf)
	
}