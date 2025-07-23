# Define el nombre de la variable y su contenido
VAR_NAME="GOPRIVATE"
VAR_CONTENT="github.com/sisoputnfrba/*"
VARIABLE="export $VAR_NAME=$VAR_CONTENT"

# Verifica si la variable ya existe en .zshrc
if grep -q "export $VAR_NAME=" ~/.bashrc; then
  # Si existe, concatena el nuevo valor
  sed -i "\|export $VAR_NAME=| s|$|,$VAR_CONTENT|" ~/.bashrc
  echo "Variable actualizada en ~/.bashrc"
else
  # Si no existe, agrégala al final del archivo
  echo "$VARIABLE" >> ~/.bashrc
  echo "Variable añadida a ~/.bashrc"
fi

git config --global user.name "<usuario>"
git config --global user.email "<mail>"
git config --global url."https://<token>@github.com/".insteadOf "https://github.com/"
